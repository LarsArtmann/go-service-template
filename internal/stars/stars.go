// Package stars answers one question about a GitHub owner's public
// repositories: who starred what, and when. It sweeps the GitHub API
// through go-github-kit, keeps the latest census behind a TTL, and derives
// every view the dashboard renders.
package stars

import (
	"sort"
	"time"
)

// RepoName is a repository's full name, "owner/name", exactly as GitHub's
// API reports it.
type RepoName string

// Login is a GitHub account name, as the API reports it.
type Login string

// Star is one stargazer event: who starred which repository, and when.
// A star GitHub recorded without a timestamp never becomes a Star: a
// history keyed on time cannot place it.
type Star struct {
	Repo  RepoName
	Login Login
	At    time.Time
}

// Repo is one public repository of the owner. Stars is GitHub's own count;
// it can exceed the number of Star events in a Snapshot when GitHub
// withheld timestamps for some stargazers, so the two are reported side by
// side and never mixed.
type Repo struct {
	Name     RepoName
	URL      string
	Stars    int
	Archived bool
}

// Snapshot is one fleet-wide census: the owner's public repositories plus
// every timestamped star event on them.
type Snapshot struct {
	Owner     string
	FetchedAt time.Time
	Repos     []Repo
	Stars     []Star
}

// RepoSummary rolls one repository up for the dashboard: GitHub's own star
// count beside the census's event rollup — who starred it, how many
// timestamped events it collected, and when the latest landed.
type RepoSummary struct {
	Repo        RepoName
	URL         string
	GitHubCount int
	Count       int
	Stargazers  []Login
	Latest      time.Time
}

// StarCount is the number of timestamped star events in the census.
func (s *Snapshot) StarCount() int {
	return len(s.Stars)
}

// Stargazers lists every account with at least one star in the census,
// sorted by name.
func (s *Snapshot) Stargazers() []Login {
	seen := make(map[Login]struct{}, len(s.Stars))
	unique := make([]Login, 0, len(s.Stars))
	for _, star := range s.Stars {
		if _, ok := seen[star.Login]; ok {
			continue
		}
		seen[star.Login] = struct{}{}
		unique = append(unique, star.Login)
	}

	sort.Slice(unique, func(i, j int) bool { return unique[i] < unique[j] })

	return unique
}

// Latest returns the newest star event of the census.
func (s *Snapshot) Latest() (Star, bool) {
	if len(s.Stars) == 0 {
		return Star{}, false
	}

	newest := s.Stars[0]
	for _, star := range s.Stars[1:] {
		if star.At.After(newest.At) {
			newest = star
		}
	}

	return newest, true
}

// Recent returns the newest n star events, newest first; a non-positive n
// returns the whole history.
func (s *Snapshot) Recent(n int) []Star {
	all := newestFirst(s.Stars)
	if n <= 0 || n >= len(all) {
		return all
	}

	return all[:n]
}

// Summaries rolls every starred repository up for the dashboard, sorted by
// event count descending and name ascending. A repository whose stars
// GitHub recorded without timestamps rolls up with Count 0 and a zero
// Latest; an event on a repository no longer in the public list (renamed,
// deleted, made private since) still shows, because history does not
// disappear with its repository.
func (s *Snapshot) Summaries() []RepoSummary {
	byRepo := make(map[RepoName]*RepoSummary, len(s.Repos))
	for _, repo := range s.Repos {
		if repo.Stars > 0 {
			byRepo[repo.Name] = &RepoSummary{
				Repo:        repo.Name,
				URL:         repo.URL,
				GitHubCount: repo.Stars,
			}
		}
	}

	for _, star := range s.Stars {
		summary, ok := byRepo[star.Repo]
		if !ok {
			summary = &RepoSummary{Repo: star.Repo}
			byRepo[star.Repo] = summary
		}

		summary.Count++
		summary.Stargazers = append(summary.Stargazers, star.Login)
		if star.At.After(summary.Latest) {
			summary.Latest = star.At
		}
	}

	summaries := make([]RepoSummary, 0, len(byRepo))
	for _, summary := range byRepo {
		sort.Slice(summary.Stargazers, func(i, j int) bool {
			return summary.Stargazers[i] < summary.Stargazers[j]
		})
		summaries = append(summaries, *summary)
	}

	sort.Slice(summaries, func(i, j int) bool {
		if summaries[i].Count != summaries[j].Count {
			return summaries[i].Count > summaries[j].Count
		}

		return summaries[i].Repo < summaries[j].Repo
	})

	return summaries
}

// newestFirst sorts a copy of events by time, newest first, ties broken by
// repository so a sweep renders deterministically.
func newestFirst(events []Star) []Star {
	sorted := make([]Star, len(events))
	copy(sorted, events)

	sort.SliceStable(sorted, func(i, j int) bool {
		if !sorted[i].At.Equal(sorted[j].At) {
			return sorted[i].At.After(sorted[j].At)
		}

		return sorted[i].Repo < sorted[j].Repo
	})

	return sorted
}
