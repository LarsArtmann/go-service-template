package api_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/example/go-service-template/internal/api"
	"github.com/example/go-service-template/internal/routing/routingtest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the JSON API", func() {
	const version = "ginkgo-1.2.3"

	var mux *http.ServeMux

	BeforeEach(func() {
		registrar := routingtest.New()
		Expect(api.Register(registrar, api.Deps{Version: version})).To(Succeed())
		mux = registrar.Mux
	})

	It("registers both routes with distinct summaries for the endpoint listing", func() {
		registrar := routingtest.New()
		Expect(api.Register(registrar, api.Deps{Version: version})).To(Succeed())

		Expect(registrar.Summary("GET /api/status")).NotTo(BeEmpty())
		Expect(registrar.Summary("POST /api/examples")).NotTo(BeEmpty())
		Expect(registrar.Summary("GET /api/status")).NotTo(Equal(registrar.Summary("POST /api/examples")))
	})

	It("wraps a refusing registrar's error instead of panicking", func() {
		refused := errors.New("register route: rejected")

		registrar := routingtest.New()
		registrar.Fail(refused)

		err := api.Register(registrar, api.Deps{Version: version})
		Expect(err).To(MatchError(ContainSubstring("register GET /api/status")))
		Expect(err).To(MatchError(ContainSubstring("register route: rejected")))
	})

	Context("GET /api/status", func() {
		It("answers 200 with status ok and the build version", func() {
			rec := serveStatus(mux, "")

			Expect(rec.Code).To(Equal(http.StatusOK))
			Expect(rec.Body.Bytes()).To(MatchJSON(`{"status":"ok","version":"` + version + `"}`))
		})

		It("gives the stable body a strong ETag and answers 304 to a matching validator", func() {
			first := serveStatus(mux, "")
			Expect(first.Code).To(Equal(http.StatusOK))

			etag := first.Header().Get("ETag")
			Expect(etag).NotTo(BeEmpty())
			Expect(etag).NotTo(HavePrefix("W/"))

			revalidated := serveStatus(mux, etag)
			Expect(revalidated.Code).To(Equal(http.StatusNotModified))
			Expect(revalidated.Body.Len()).To(BeZero())
			Expect(revalidated.Header().Get("ETag")).To(Equal(etag))
		})

		It("answers a fresh 200 body when the validator is stale", func() {
			first := serveStatus(mux, "")
			stale := serveStatus(mux, `"stale-validator"`)

			Expect(stale.Code).To(Equal(http.StatusOK))
			Expect(stale.Body.String()).To(Equal(first.Body.String()))
		})
	})

	Context("POST /api/examples", func() {
		It("answers 201 Created with the bound name", func() {
			rec := serveExample(mux, `{"name":"demo"}`)

			Expect(rec.Code).To(Equal(http.StatusCreated))
			Expect(rec.Body.Bytes()).To(MatchJSON(`{"name":"demo"}`))
		})

		DescribeTable("rejects an invalid request with a classified 400 and no internals",
			func(body, wantCode, wantMessage string) {
				const secret = "client-secret-value"

				rec := serveExample(mux, body)

				Expect(rec.Code).To(Equal(http.StatusBadRequest))
				Expect(rec.Header().Get("Content-Type")).To(Equal("application/json"))
				Expect(rec.Body.String()).To(ContainSubstring(`"family":"rejection"`))
				Expect(rec.Body.String()).To(ContainSubstring(`"code":"` + wantCode + `"`))
				Expect(rec.Body.String()).To(ContainSubstring(`"message":"` + wantMessage + `"`))
				Expect(rec.Body.String()).NotTo(ContainSubstring(secret))
				Expect(rec.Body.String()).NotTo(ContainSubstring("createExampleRequest"))
			},
			Entry("an empty name", `{"name":""}`, "example.name_required",
				`[rejection:example.name_required] name is required`),
			Entry("a malformed JSON body", `{"name":"client-secret-value",`, "bind.invalid_body",
				"request body is not valid JSON for this type"),
			Entry("an empty body", ``, "bind.empty_body", "request body is empty: expected JSON"),
		)
	})

	Context("an unknown path", func() {
		It("falls through to the mux's 404", func() {
			rec := send(mux, http.MethodGet, "/nope", "")

			Expect(rec.Code).To(Equal(http.StatusNotFound))
		})
	})
})

func send(mux *http.ServeMux, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(context.Background(), method, path, strings.NewReader(body))

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, request)

	return rec
}

func serveStatus(mux *http.ServeMux, ifNoneMatch string) *httptest.ResponseRecorder {
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/api/status", nil)
	if ifNoneMatch != "" {
		request.Header.Set("If-None-Match", ifNoneMatch)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, request)

	return rec
}

func serveExample(mux *http.ServeMux, body string) *httptest.ResponseRecorder {
	return send(mux, http.MethodPost, "/api/examples", body)
}
