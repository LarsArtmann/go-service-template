package api_test

import (
	"errors"
	"testing"

	"github.com/LarsArtmann/stargazer-log/internal/api"
	"github.com/LarsArtmann/stargazer-log/internal/routing/routingtest"
)

// The registry seam: what the package registers carries a one-line summary,
// and a registrar that refuses surfaces as a wrapped error instead of a
// panic — the service's Handle turns a bad pattern into appkit.route_rejected.
func TestRegister_RecordsEachRouteWithItsSummary(t *testing.T) {
	t.Parallel()

	registrar := routingtest.New()
	if err := api.Register(registrar, api.Deps{Version: testVersion, Stars: &fixtureCensus{snapshot: testSnapshot()}}); err != nil {
		t.Fatalf("api.Register() error = %v", err)
	}

	registered := []string{"GET /api/status", "GET /api/stars", "POST /api/sweeps"}

	for _, pattern := range registered {
		if summary := registrar.Summary(pattern); summary == "" {
			t.Errorf("%s was registered without a summary; the endpoint listing would show it blank", pattern)
		}
	}

	if first := registrar.Summary("GET /api/status"); first == registrar.Summary("GET /api/stars") {
		t.Errorf("two routes carry the same summary %q; the listing could not tell them apart", first)
	}
}

func TestRegister_WrapsARefusingRegistrar(t *testing.T) {
	t.Parallel()

	refused := errors.New("register route: rejected")

	registrar := routingtest.New()
	registrar.Fail(refused)

	err := api.Register(registrar, api.Deps{Version: testVersion, Stars: &fixtureCensus{snapshot: testSnapshot()}})
	if err == nil {
		t.Fatal("api.Register() error = nil, want the registrar's refusal wrapped")
	}

	if !errors.Is(err, refused) {
		t.Fatalf("api.Register() error = %v, want it to wrap %v", err, refused)
	}
}
