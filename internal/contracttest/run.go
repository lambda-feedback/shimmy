package contracttest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/lambda-feedback/shimmy/internal/server"
)

// Absent, as an expected header value, asserts the header is not sent.
const Absent = "<absent>"

// Case is one contract request/response pair. JSON bodies are written as raw
// strings and compared semantically, so whitespace and key order don't matter.
type Case struct {
	Name string

	// Description says what behaviour the case freezes.
	Description string

	// AuthKey configures AUTH_KEY for the case ("" disables auth).
	AuthKey string

	// VersionVariants runs the case twice: with no X-Api-Version header and
	// with "X-Api-Version: 0.1.0". Both must produce the same response.
	VersionVariants bool

	// SpecValid asserts the response validates against the embedded µEd
	// 0.1.0 OpenAPI spec.
	SpecValid bool

	Request Request
	Worker  []Call
	Expect  Expect

	// ExpectByStack overrides Expect for a named stack ("standalone",
	// "lambda-apigw-v1", "lambda-apigw-v2") where deployments differ today.
	ExpectByStack map[string]Expect

	// WorkerByStack overrides Worker for a named stack, e.g. when one
	// deployment rejects the request before it reaches the worker.
	WorkerByStack map[string][]Call
}

// Request is the HTTP request a case sends.
type Request struct {
	Method  string
	Path    string
	Headers map[string]string

	// Body is sent verbatim ("" sends no body), so it may be invalid JSON.
	Body string
}

// Expect is the response a case expects.
type Expect struct {
	Status int

	// Headers lists headers that must match exactly; Absent means not sent.
	Headers map[string]string

	// Body, when set, must be JSON-equal to the response body.
	Body string

	// BodyContains, when set, must be a substring of the response body.
	BodyContains string
}

// HTTPRequest is the transport-neutral request handed to a Stack.
type HTTPRequest struct {
	Method string
	Path   string
	Header http.Header
	Body   []byte
}

// HTTPResponse is the transport-neutral response a Stack returns.
type HTTPResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

// Stack serves a request through one real deployment composition.
type Stack struct {
	Name string
	Send func(t *testing.T, handlers []*server.HttpHandler, req HTTPRequest) HTTPResponse
}

type variant struct {
	name    string
	headers map[string]string
}

func (c Case) variants() []variant {
	if !c.VersionVariants {
		return []variant{{}}
	}
	return []variant{
		{name: "no-version-header"},
		{name: "version-0.1.0", headers: map[string]string{"X-Api-Version": "0.1.0"}},
	}
}

// Run replays every case through the stack.
func Run(t *testing.T, stack Stack, cases []Case) {
	t.Helper()
	seen := map[string]bool{}
	for _, c := range cases {
		if c.Name == "" || seen[c.Name] {
			t.Fatalf("case names must be unique and non-empty: %q", c.Name)
		}
		seen[c.Name] = true

		for _, v := range c.variants() {
			name := c.Name
			if v.name != "" {
				name += "/" + v.name
			}
			t.Run(name, func(t *testing.T) {
				runCase(t, stack, c, v)
			})
		}
	}
}

func runCase(t *testing.T, stack Stack, c Case, v variant) {
	calls := c.Worker
	if override, ok := c.WorkerByStack[stack.Name]; ok {
		calls = override
	}
	rt := NewFakeRuntime(t, calls)
	handlers := Routes(t, rt, c.AuthKey)

	req := HTTPRequest{
		Method: c.Request.Method,
		Path:   c.Request.Path,
		Header: http.Header{},
		Body:   []byte(c.Request.Body),
	}
	for k, val := range c.Request.Headers {
		req.Header.Set(k, val)
	}
	for k, val := range v.headers {
		req.Header.Set(k, val)
	}

	resp := stack.Send(t, handlers, req)

	want := c.Expect
	if override, ok := c.ExpectByStack[stack.Name]; ok {
		want = override
	}
	checkResponse(t, want, resp)
	rt.AssertDone()

	if c.SpecValid {
		ValidateMuEd010Response(t, req, resp)
	}
}

func checkResponse(t *testing.T, want Expect, got HTTPResponse) {
	t.Helper()
	if got.Status != want.Status {
		t.Errorf("status = %d, want %d\nbody: %s", got.Status, want.Status, got.Body)
	}
	for k, v := range want.Headers {
		values, present := got.Header[http.CanonicalHeaderKey(k)]
		switch {
		case v == Absent && present:
			t.Errorf("header %s = %q, want absent", k, values)
		case v != Absent && got.Header.Get(k) != v:
			t.Errorf("header %s = %q, want %q", k, got.Header.Get(k), v)
		}
	}
	if want.Body != "" && !JSONEqual([]byte(want.Body), got.Body) {
		t.Errorf("body mismatch\n got: %s\nwant: %s", bytes.TrimSpace(got.Body), compact([]byte(want.Body)))
	}
	if want.BodyContains != "" && !strings.Contains(string(got.Body), want.BodyContains) {
		t.Errorf("body %q does not contain %q", got.Body, want.BodyContains)
	}
}

func compact(b []byte) []byte {
	var buf bytes.Buffer
	if json.Compact(&buf, b) != nil {
		return b
	}
	return buf.Bytes()
}
