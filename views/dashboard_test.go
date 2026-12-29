package views_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/LarsArtmann/stargazer-log/internal/routing/routingtest"
	"github.com/LarsArtmann/stargazer-log/internal/stars"
	"github.com/LarsArtmann/stargazer-log/views"
)

func TestMount_RootPageRendersTheCensus(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{snapshot: testSnapshot(), authed: true})

	for _, want := range []string{
		"Star history",
		"Recent stars",
		"the newest 2 of 2",
		"larsartmann/loved",
		"ada",
		"grace",
		"https://github.com/larsartmann/loved",
		"https://github.com/ada",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("GET / does not render %q; page:\n%s", want, page)
		}
	}

	if strings.Contains(page, "larsartmann/quiet") {
		t.Error("GET / renders the zero-star repository in the rollup")
	}
}

func TestMount_RootPageEscapesAHostileVersion(t *testing.T) {
	t.Parallel()

	const (
		hostile = `<script>alert("x")</script>`
		escaped = `&lt;script&gt;alert(&#34;x&#34;)&lt;/script&gt;`
	)

	page := serveRootWith(t, &fixtureCensus{snapshot: testSnapshot(), authed: true}, hostile)

	if !strings.Contains(page, escaped) {
		t.Errorf("GET / does not carry the HTML-escaped version %q; page:\n%s", escaped, page)
	}

	if strings.Contains(page, hostile) {
		t.Errorf("GET / renders the hostile version verbatim; page:\n%s", page)
	}
}

func TestMount_UnauthenticatedCensusWarns(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{snapshot: testSnapshot()})

	if !strings.Contains(page, "No GitHub token") {
		t.Errorf("GET / does not warn about the missing token; page:\n%s", page)
	}
}

func TestMount_SweepErrorBesideASnapshotWarns(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{
		snapshot: testSnapshot(),
		err:      errors.New("the sweep timed out"),
		authed:   true,
	})

	if !strings.Contains(page, "The latest sweep failed") {
		t.Errorf("GET / does not warn about the failed sweep; page:\n%s", page)
	}

	if !strings.Contains(page, "larsartmann/loved") {
		t.Errorf("GET / dropped the last good snapshot beside the error; page:\n%s", page)
	}
}

func TestMount_FailedSweepRendersTheFix(t *testing.T) {
	t.Parallel()

	page := serveRootWith(t, &fixtureCensus{err: errors.New("rate limited")})

	if !strings.Contains(page, "The GitHub sweep failed") {
		t.Errorf("GET / does not report the failed sweep; page:\n%s", page)
	}

	for _, want := range []string{"rate limited", "GITHUB_TOKEN"} {
		if !strings.Contains(page, want) {
			t.Errorf("GET / does not carry %q in the fix; page:\n%s", want, page)
		}
	}
}

func TestMount_EmptyCensusRendersTheEmptyState(t *testing.T) {
	t.Parallel()

	empty := &stars.Snapshot{
		Owner:     "larsartmann",
		FetchedAt: time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
		Repos:     []stars.Repo{{Name: "larsartmann/quiet", URL: "https://github.com/larsartmann/quiet", Stars: 0}},
	}

	page := serveRootWith(t, &fixtureCensus{snapshot: empty, authed: true})

	if !strings.Contains(page, "No stars yet") {
		t.Errorf("GET / does not render the empty state; page:\n%s", page)
	}
}

func TestMount_RefreshParamSweepsAgain(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	census := &fixtureCensus{snapshot: testSnapshot(), authed: true}
	views.Mount(registrar, serviceName, "test", census)

	rec := newRecorder()
	registrar.Mux.ServeHTTP(rec, newRootRequest(t, "/?refresh=1"))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /?refresh=1 status = %d, want %d", rec.Code, http.StatusOK)
	}

	if got := census.refreshes.Load(); got != 1 {
		t.Errorf("GET /?refresh=1 forced %d refreshes, want 1", got)
	}
}
