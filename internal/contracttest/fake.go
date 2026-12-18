// Package contracttest freezes shimmy's public HTTP contract (the legacy API
// and µEd 0.1.0) as table-driven request/response cases, and replays them
// through each real deployment stack (standalone server or AWS Lambda proxy)
// backed by a scripted fake worker.
//
// It is test support only: production code never imports it.
package contracttest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"

	"github.com/lambda-feedback/shimmy/internal/execution/supervisor"
	"github.com/lambda-feedback/shimmy/runtime"
)

// Call is one scripted worker interaction. Calls are consumed in order; a
// request that makes more, fewer or different calls than scripted fails.
// JSON fields are raw strings.
type Call struct {
	// Op is the runtime method expected: "handle" (default), "chat" or
	// "chatHealth".
	Op string

	// Command is the worker command expected for "handle" (eval, preview,
	// healthcheck). Ignored for chat ops.
	Command string

	// Data, when set, is the exact worker request data expected (JSON-equal).
	Data string

	// Result is returned as {"command": Command, "result": Result}.
	Result string

	// Response, when set, is returned verbatim instead of wrapping Result.
	Response string

	// Error, when set, makes the call fail with the matching worker error.
	Error *CallError
}

// CallError describes a worker failure.
type CallError struct {
	// Kind is one of invalid_submission, upstream_timeout,
	// upstream_unavailable, function_timeout or generic.
	Kind    string
	Message string
}

func (e *CallError) err() error {
	var err error
	switch e.Kind {
	case "invalid_submission":
		err = &supervisor.InvalidSubmissionError{Message: e.Message}
	case "upstream_timeout":
		err = &supervisor.UpstreamError{Message: e.Message, Timeout: true}
	case "upstream_unavailable":
		err = &supervisor.UpstreamError{Message: e.Message}
	case "function_timeout":
		err = &supervisor.FunctionTimeoutError{Message: e.Message}
	case "generic":
		return errors.New(e.Message)
	default:
		return fmt.Errorf("contracttest: unknown error kind %q", e.Kind)
	}
	// wrap typed errors the way the dispatcher does, so the tests also
	// prove shimmy unwraps them
	return fmt.Errorf("dispatcher send: %w", err)
}

// FakeRuntime is a runtime.Runtime that replays a script of worker calls.
type FakeRuntime struct {
	t     testing.TB
	mu    sync.Mutex
	calls []Call
	next  int
}

var _ runtime.Runtime = (*FakeRuntime)(nil)

// NewFakeRuntime returns a runtime that expects exactly the given calls.
func NewFakeRuntime(t testing.TB, calls []Call) *FakeRuntime {
	return &FakeRuntime{t: t, calls: calls}
}

// AssertDone fails the test if scripted calls were not made.
func (f *FakeRuntime) AssertDone() {
	f.t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.next != len(f.calls) {
		f.t.Errorf("worker: %d of %d scripted calls made", f.next, len(f.calls))
	}
}

func (f *FakeRuntime) take(op, command string, data map[string]any) (Call, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.next >= len(f.calls) {
		f.t.Errorf("worker: unexpected call #%d op=%s command=%s data=%s", f.next+1, op, command, mustJSON(data))
		return Call{}, false
	}
	c := f.calls[f.next]
	f.next++

	wantOp := c.Op
	if wantOp == "" {
		wantOp = "handle"
	}
	if wantOp != op {
		f.t.Errorf("worker call #%d: op = %s, want %s", f.next, op, wantOp)
	}
	if op == "handle" && c.Command != command {
		f.t.Errorf("worker call #%d: command = %s, want %s", f.next, command, c.Command)
	}
	if c.Data != "" {
		if !JSONEqual([]byte(c.Data), mustJSON(data)) {
			f.t.Errorf("worker call #%d: data mismatch\n got: %s\nwant: %s", f.next, mustJSON(data), c.Data)
		}
	}
	return c, true
}

func (f *FakeRuntime) reply(c Call, command string) (map[string]any, error) {
	if c.Error != nil {
		return nil, c.Error.err()
	}
	if c.Response != "" {
		return f.object(c.Response), nil
	}
	return map[string]any{"command": command, "result": f.object(c.Result)}, nil
}

// object decodes a scripted JSON object; a typo in a case fails the test.
func (f *FakeRuntime) object(s string) map[string]any {
	if s == "" {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		f.t.Errorf("worker script: invalid JSON %q: %v", s, err)
	}
	return m
}

func (f *FakeRuntime) Handle(_ context.Context, req runtime.EvaluationRequest) (runtime.EvaluationResponse, error) {
	c, ok := f.take("handle", string(req.Command), req.Data)
	if !ok {
		return nil, errors.New("contracttest: unexpected worker call")
	}
	return f.reply(c, string(req.Command))
}

func (f *FakeRuntime) Chat(_ context.Context, req runtime.ChatRequest) (runtime.ChatResponse, error) {
	c, ok := f.take("chat", "", req.Data)
	if !ok {
		return runtime.ChatResponse{}, errors.New("contracttest: unexpected worker call")
	}
	resp, err := f.reply(c, string(runtime.CommandChat))
	return runtime.ChatResponse{Data: resp}, err
}

func (f *FakeRuntime) ChatHealth(_ context.Context) (runtime.ChatResponse, error) {
	c, ok := f.take("chatHealth", "", nil)
	if !ok {
		return runtime.ChatResponse{}, errors.New("contracttest: unexpected worker call")
	}
	resp, err := f.reply(c, string(runtime.CommandChatHealth))
	return runtime.ChatResponse{Data: resp}, err
}

func (f *FakeRuntime) Start(context.Context) error    { return nil }
func (f *FakeRuntime) Shutdown(context.Context) error { return nil }

// JSONEqual reports whether two JSON documents are semantically equal.
func JSONEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	return reflect.DeepEqual(x, y)
}

func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte(fmt.Sprintf("%#v", v))
	}
	return b
}
