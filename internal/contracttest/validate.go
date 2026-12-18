package contracttest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/legacy"

	"github.com/lambda-feedback/shimmy/runtime/schema"
)

var (
	muEd010Once   sync.Once
	muEd010Router routers.Router
	muEd010Err    error
)

func muEd010() (routers.Router, error) {
	muEd010Once.Do(func() {
		loader := openapi3.NewLoader()
		loader.IsExternalRefsAllowed = true
		var spec *openapi3.T
		spec, muEd010Err = loader.LoadFromData(schema.OpenAPISpec)
		if muEd010Err != nil {
			return
		}
		muEd010Router, muEd010Err = legacy.NewRouter(spec,
			openapi3.IsOpenAPI31OrLater(),
			openapi3.AllowExtraSiblingFields("description", "summary"),
		)
	})
	return muEd010Router, muEd010Err
}

// canonicalMuEdPath maps a possibly prefixed path (e.g. /fn-staging/evaluate)
// to the route it is served by, as server.NormalizePath does.
func canonicalMuEdPath(p string) string {
	for _, suffix := range []string{"/evaluate/health", "/evaluate", "/chat/health", "/chat"} {
		if strings.HasSuffix(p, suffix) {
			return suffix
		}
	}
	return p
}

// ValidateMuEd010Response checks resp against the µEd 0.1.0 OpenAPI spec for
// the operation req was routed to.
func ValidateMuEd010Response(t *testing.T, req HTTPRequest, resp HTTPResponse) {
	t.Helper()

	router, err := muEd010()
	if err != nil {
		t.Fatalf("loading µEd 0.1.0 spec: %v", err)
	}

	r := httptest.NewRequest(req.Method, canonicalMuEdPath(req.Path), bytes.NewReader(req.Body))
	r.Header = req.Header.Clone()
	route, params, err := router.FindRoute(r)
	if err != nil {
		t.Fatalf("no µEd 0.1.0 route for %s %s: %v", req.Method, req.Path, err)
	}

	in := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: &openapi3filter.RequestValidationInput{
			Request:    r,
			PathParams: params,
			Route:      route,
			Options:    &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
		},
		Status: resp.Status,
		Header: http.Header(resp.Header),
		Body:   io.NopCloser(bytes.NewReader(resp.Body)),
	}
	if err := openapi3filter.ValidateResponse(context.Background(), in); err != nil {
		t.Errorf("response does not match µEd 0.1.0 spec: %v", err)
	}
}
