package views

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/LarsArtmann/stargazer-log/internal/stars"
	"github.com/a-h/templ"
)

// recentStars is how many newest events the dashboard's feed renders; the
// full census stays on the JSON surface.
const recentStars = 100

// renderDashboard builds the page's content: a forced sweep when the
// request asks for one (?refresh=1), then the census beside a sweep
// failure, or the sweep-failure card when nothing was ever swept.
func renderDashboard(r *http.Request, census StarsProvider, version string) (templ.Component, error) {
	if r.URL.Query().Has("refresh") {
		_, _ = census.Refresh(r.Context())
	}

	snap, err := census.Snapshot(r.Context())
	if snap == nil {
		cause := err
		if cause == nil {
			cause = errors.New("the sweep returned no data")
		}

		return sweepFailed(cause, version), nil
	}

	return dashboard(snap, err, census.Authenticated(), version), nil
}

// sweepFix builds the sweep-failure message: what failed, and the one fix
// that covers every cause met so far.
func sweepFix(cause error) string {
	return fmt.Sprintf(
		"%v. Nothing was lost: the dashboard serves no partial data. Put a personal access token in GITHUB_TOKEN (or GH_TOKEN) and reload; without a token GitHub allows 60 requests per hour, and the first sweep of a large fleet can exhaust them.",
		cause,
	)
}

// profileURL points at a stargazer's GitHub profile.
func profileURL(login stars.Login) string {
	return "https://github.com/" + string(login)
}

// repoURL returns the census's stored URL for a repository, falling back to
// one built from the name for events whose repository left the public list.
func repoURL(snap *stars.Snapshot, repo stars.RepoName) string {
	for _, r := range snap.Repos {
		if r.Name == repo && r.URL != "" {
			return r.URL
		}
	}

	return "https://github.com/" + string(repo)
}

// loginNames renders stargazer logins for one table cell.
func loginNames(logins []stars.Login) string {
	names := make([]string, len(logins))
	for i, login := range logins {
		names[i] = string(login)
	}

	return strings.Join(names, ", ")
}
