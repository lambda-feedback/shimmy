package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"
	"github.com/stretchr/testify/require"
)

// knownBadExamples lists request examples in the embedded spec that do not
// match the spec's own schemas, keyed "METHOD path example". They are upstream
// spec bugs, not shimmy bugs; keeping them listed means a spec bump that fixes
// or adds one is noticed.
var knownBadExamples = map[string]string{}

// TestOpenAPISpec_RequestExamplesValidate checks every JSON request example in
// the embedded µEd spec against the same request validator the OpenAPI
// middleware uses, so drift between the spec and the validator shows up here
// rather than as unexpected 400s.
func TestOpenAPISpec_RequestExamplesValidate(t *testing.T) {
	spec, err := LoadOpenAPISpec()
	require.NoError(t, err)

	router, err := legacy.NewRouter(spec,
		openapi3.IsOpenAPI31OrLater(),
		openapi3.AllowExtraSiblingFields("description", "summary"),
	)
	require.NoError(t, err)

	paths := spec.Paths.InMatchingOrder()
	sort.Strings(paths)

	seen := 0
	for _, path := range paths {
		for method, op := range spec.Paths.Value(path).Operations() {
			if op.RequestBody == nil || op.RequestBody.Value == nil {
				continue
			}
			media := op.RequestBody.Value.Content.Get("application/json")
			if media == nil {
				continue
			}
			names := make([]string, 0, len(media.Examples))
			for name := range media.Examples {
				names = append(names, name)
			}
			sort.Strings(names)

			for _, name := range names {
				ex := media.Examples[name]
				if ex == nil || ex.Value == nil {
					continue
				}
				seen++
				key := strings.Join([]string{method, path, name}, " ")
				t.Run(key, func(t *testing.T) {
					if reason, bad := knownBadExamples[key]; bad {
						t.Skip(reason)
					}

					body, err := json.Marshal(ex.Value.Value)
					require.NoError(t, err)

					r := httptest.NewRequest(method, path, bytes.NewReader(body))
					r.Header.Set("Content-Type", "application/json")
					route, params, err := router.FindRoute(r)
					require.NoError(t, err)

					err = openapi3filter.ValidateRequest(context.Background(), &openapi3filter.RequestValidationInput{
						Request:    r,
						PathParams: params,
						Route:      route,
						Options:    &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
					})
					if err != nil {
						t.Errorf("example %q does not validate against the spec: %v", name, firstLine(err.Error()))
					}
				})
			}
		}
	}
	require.NotZero(t, seen, "no request examples found in the embedded spec")
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}
