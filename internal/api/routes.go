// Package api owns the service's JSON routes: the build status and the
// star census, both the httpx return-(T, error) shape: nil error → JSON
// 200, classified error → the no-leak error contract (same taxonomy as the
// preset's error pages).
package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/routing"
	"github.com/LarsArtmann/stargazer-log/internal/stars"
	"github.com/larsartmann/go-appkit/httpx"
)

// Deps carries what handlers need. Keep it explicit — no package globals.
type Deps struct {
	Version string
	Stars   StarsProvider
}

// StarsProvider serves the latest star census. *stars.Service is the
// production implementation; the interface keeps the routes testable on a
// fixture.
type StarsProvider interface {
	Snapshot(ctx context.Context) (*stars.Snapshot, error)
	Refresh(ctx context.Context) (*stars.Snapshot, error)
}

type statusResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// sweepRequest is the wire adapter for POST /api/sweeps. The sweep carries
// no options, so the body is an empty object; the bind still reads it,
// which keeps the standard 1 MiB limit armed on this surface.
type sweepRequest struct{}

// starsResponse is the wire shape of the census: every field carries a json
// tag, and an untagged domain struct is never serialized.
type starsResponse struct {
	Owner     string     `json:"owner"`
	FetchedAt time.Time  `json:"fetched_at"`
	RepoCount int        `json:"repo_count"`
	Repos     []repoJSON `json:"repos"`
	StarCount int        `json:"star_count"`
	Stars     []starJSON `json:"stars"`
}

type repoJSON struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Stars    int    `json:"stars"`
	Archived bool   `json:"archived"`
}

type starJSON struct {
	Repo  string    `json:"repo"`
	Login string    `json:"login"`
	At    time.Time `json:"at"`
}

// toStarsResponse maps the census onto its wire shape.
func toStarsResponse(snap *stars.Snapshot) *starsResponse {
	repos := make([]repoJSON, len(snap.Repos))
	for i, repo := range snap.Repos {
		repos[i] = repoJSON{
			Name:     string(repo.Name),
			URL:      repo.URL,
			Stars:    repo.Stars,
			Archived: repo.Archived,
		}
	}

	events := make([]starJSON, len(snap.Stars))
	for i, star := range snap.Stars {
		events[i] = starJSON{
			Repo:  string(star.Repo),
			Login: string(star.Login),
			At:    star.At,
		}
	}

	return &starsResponse{
		Owner:     snap.Owner,
		FetchedAt: snap.FetchedAt,
		RepoCount: len(snap.Repos),
		Repos:     repos,
		StarCount: snap.StarCount(),
		Stars:     events,
	}
}

// Register mounts every route on the registrar. Pattern strings are
// ServeMux patterns — method + path; unmatched paths fall through to the
// preset's pretty 404. The composition root passes the preset's Service, so
// each route is served AND listed under its summary; a pattern the mux
// rejects comes back as an error (appkit.route_rejected) instead of the
// panic the bare mux raises.
func Register(r routing.Registrar, deps Deps) error {
	// The status body is byte-stable for one build, so Conditional can hash
	// it into a strong ETag: a poller that sends If-None-Match gets a 304
	// instead of the body, and a plain GET is unchanged.
	if err := r.Handle("GET /api/status", httpx.Conditional(httpx.ResultHandler(
		func(_ *httpx.Context) (*statusResponse, error) {
			return &statusResponse{Status: "ok", Version: deps.Version}, nil
		},
	)), "service status and build version, ETag-cached"); err != nil {
		return fmt.Errorf("register GET /api/status: %w", err)
	}

	// The census sweeps GitHub on demand behind its TTL, so its body is
	// only byte-stable between sweeps: Conditional hashes it into a strong
	// ETag, and a poller that sends If-None-Match gets a 304 until the next
	// sweep changes the data. A failed sweep classifies as a transient
	// failure and answers the family default, not the raw cause.
	if err := r.Handle("GET /api/stars", httpx.Conditional(httpx.ResultHandler(
		func(c *httpx.Context) (*starsResponse, error) {
			snap, err := deps.Stars.Snapshot(c.Request.Context())
			if err != nil {
				return nil, err
			}

			return toStarsResponse(snap), nil
		},
	)), "the star census as JSON, swept behind its TTL, ETag-cached"); err != nil {
		return fmt.Errorf("register GET /api/stars: %w", err)
	}

	// The sweep command is the programmable refresh the dashboard's
	// "sweep again" link imitates: it forces a full sweep now and answers
	// the fresh census. The body is an empty object.
	if err := r.Handle("POST /api/sweeps", httpx.ResultHandlerWithValidation(
		func(c *httpx.Context, _ sweepRequest) (httpx.Status[*starsResponse], error) {
			snap, err := deps.Stars.Refresh(c.Request.Context())
			if err != nil {
				return httpx.Status[*starsResponse]{}, err
			}

			return httpx.WithStatus(http.StatusOK, toStarsResponse(snap)), nil
		},
	), "force a GitHub sweep now, answer the fresh census; body: {}"); err != nil {
		return fmt.Errorf("register POST /api/sweeps: %w", err)
	}

	return nil
}
