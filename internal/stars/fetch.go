package stars

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	githubkit "github.com/LarsArtmann/go-github-kit"
	gh "github.com/google/go-github/v69/github"
	"golang.org/x/sync/errgroup"
)

// Sweep bounds, named so the values read as policy rather than magic: one
// sweep covers up to 1,000 public repositories with up to 1,000 stargazers
// each, four repositories' stargazer lists in flight at once.
const (
	reposPerPage     = 100
	reposMaxPages    = 10
	starsPerPage     = 100
	starsMaxPages    = 10
	repoSweepWorkers = 4
)

// Fetcher sweeps GitHub for one owner's public repositories and their
// stargazers. The kernel applies the kit's rate-limit gate, retry with
// backoff and ETag conditional caching, so a sweep re-run mostly answers
// from 304s and costs almost nothing against the API budget.
type Fetcher struct {
	kernel *githubkit.Kernel
	owner  string
	now    func() time.Time

	authenticated bool
}

// Authenticated reports whether the fetcher carries a token. Without one
// GitHub allows 60 requests per hour and IP, which a first sweep of a
// large fleet can exhaust; the fix is a GITHUB_TOKEN in the environment.
func (f *Fetcher) Authenticated() bool {
	return f.authenticated
}

// NewFetcher resolves the token from GITHUB_TOKEN, then GH_TOKEN. With
// neither set it degrades to unauthenticated instead of failing: a small
// fleet still sweeps fine, and the dashboard names the missing token
// rather than a dead service.
func NewFetcher(owner string) (*Fetcher, error) {
	kernel, err := githubkit.New(
		githubkit.WithAuthTokenFromEnv(),
		githubkit.WithETagCache(nil),
	)
	authenticated := true
	if errors.Is(err, githubkit.ErrAuthRequired) {
		authenticated = false
		kernel, err = githubkit.New(githubkit.WithETagCache(nil))
	}
	if err != nil {
		return nil, fmt.Errorf("build github client: %w", err)
	}

	return &Fetcher{kernel: kernel, owner: owner, now: time.Now, authenticated: authenticated}, nil
}

// Fetch sweeps the owner's public repositories and then each starred
// repository's stargazers, and returns the census.
func (f *Fetcher) Fetch(ctx context.Context) (*Snapshot, error) {
	repos, err := f.repositories(ctx)
	if err != nil {
		return nil, fmt.Errorf("list repositories: %w", err)
	}

	events, err := f.events(ctx, repos)
	if err != nil {
		return nil, fmt.Errorf("list stargazers: %w", err)
	}

	return &Snapshot{
		Owner:     f.owner,
		FetchedAt: f.now(),
		Repos:     repos,
		Stars:     events,
	}, nil
}

// repositories lists the owner's public repositories, forks excluded: a
// fork's stars praise the upstream, not this owner.
func (f *Fetcher) repositories(ctx context.Context) ([]Repo, error) {
	pages := githubkit.PaginationOptions{
		MaxPages:    reposMaxPages,
		PerPage:     reposPerPage,
		Concurrency: repoSweepWorkers,
	}

	listed, err := githubkit.FetchPages(ctx, pages, func(ctx context.Context, page int) ([]*gh.Repository, error) {
		repos, _, err := f.kernel.Repositories.ListByUser(ctx, f.owner, &gh.RepositoryListByUserOptions{
			Type:        "public",
			ListOptions: gh.ListOptions{Page: page, PerPage: reposPerPage},
		})
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", page, err)
		}

		return repos, nil
	})
	if err != nil {
		return nil, err
	}

	repos := make([]Repo, 0, len(listed))
	for _, repository := range listed {
		if repository.GetFork() {
			continue
		}

		repos = append(repos, Repo{
			Name:     RepoName(repository.GetFullName()),
			URL:      repository.GetHTMLURL(),
			Stars:    repository.GetStargazersCount(),
			Archived: repository.GetArchived(),
		})
	}

	sort.Slice(repos, func(i, j int) bool { return repos[i].Name < repos[j].Name })

	return repos, nil
}

// events collects the star events of every repository GitHub says has
// stars, the sweeps running bounded-concurrent across repositories.
func (f *Fetcher) events(ctx context.Context, repos []Repo) ([]Star, error) {
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(repoSweepWorkers)

	var (
		mu     sync.Mutex
		events []Star
	)

	for _, repo := range repos {
		if repo.Stars == 0 {
			continue
		}

		group.Go(func() error {
			collected, err := f.stargazers(ctx, repo.Name)
			if err != nil {
				return err
			}

			mu.Lock()
			events = append(events, collected...)
			mu.Unlock()

			return nil
		})
	}

	if err := group.Wait(); err != nil {
		return nil, err
	}

	return events, nil
}

// stargazers lists one repository's stargazers with their star timestamps.
func (f *Fetcher) stargazers(ctx context.Context, repo RepoName) ([]Star, error) {
	owner, name, ok := splitRepoName(repo)
	if !ok {
		return nil, fmt.Errorf("split repo name %q", repo)
	}

	pages := githubkit.PaginationOptions{
		MaxPages:    starsMaxPages,
		PerPage:     starsPerPage,
		Concurrency: 2,
	}

	listed, err := githubkit.FetchPages(ctx, pages, func(ctx context.Context, page int) ([]*gh.Stargazer, error) {
		stargazers, _, err := f.kernel.Activity.ListStargazers(ctx, owner, name, &gh.ListOptions{
			Page:    page,
			PerPage: starsPerPage,
		})
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", page, err)
		}

		return stargazers, nil
	})
	if err != nil {
		return nil, fmt.Errorf("list stargazers of %s: %w", repo, err)
	}

	events := make([]Star, 0, len(listed))
	for _, stargazer := range listed {
		at, ok := starredAt(stargazer)
		if !ok {
			continue
		}

		events = append(events, Star{
			Repo:  repo,
			Login: Login(stargazer.GetUser().GetLogin()),
			At:    at,
		})
	}

	return events, nil
}

// splitRepoName cuts "owner/name" into its two halves.
func splitRepoName(repo RepoName) (owner, name string, ok bool) {
	owner, name, ok = strings.Cut(string(repo), "/")

	return owner, name, ok
}

// starredAt reports the moment GitHub recorded the star; false when GitHub
// withheld it, which excludes the event from a history keyed on time.
func starredAt(stargazer *gh.Stargazer) (time.Time, bool) {
	if stargazer == nil || stargazer.StarredAt == nil {
		return time.Time{}, false
	}

	return stargazer.StarredAt.Time, true
}
