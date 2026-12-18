package contracttest

// LegacyCases freezes the legacy command API: any path not ending in a µEd
// route, with the command taken from the command header.
func LegacyCases() []Case {
	return []Case{
		{
			Name:        "auth-accepted",
			Description: "With AUTH_KEY set, the matching api-key is accepted.",
			AuthKey:     "secret",
			Request:     post("/", legacyEvalBody, "command", "eval", "api-key", "secret"),
			Worker: []Call{
				handle("eval", legacyEvalBody, correctResult),
			},
			Expect: legacyJSON(200, correctEnvelope),
		},
		{
			Name:        "auth-missing",
			Description: "With AUTH_KEY set, a missing api-key is rejected.",
			AuthKey:     "secret",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Expect:      plainText(401, "unauthorized"),
		},
		{
			Name:        "auth-rejected",
			Description: "With AUTH_KEY set, a wrong api-key is rejected before the worker is called.",
			AuthKey:     "secret",
			Request:     post("/", legacyEvalBody, "command", "eval", "api-key", "wrong"),
			Expect:      plainText(401, "unauthorized"),
		},
		{
			Name:        "cases-first-match-with-mark",
			Description: "When eval is incorrect, cases are tried in order; the first match replaces the feedback, sets matched_case, and mark 1 makes it correct.",
			Request:     post("/", `{"response": "b", "answer": "x", "params": {"strict_syntax": false, "cases": [{"answer": "a", "feedback": "case 0 feedback"}, {"answer": "b", "feedback": "case 1 feedback", "mark": 1}]}}`, "command", "eval"),
			Worker: []Call{
				handle("eval", `{"response": "b", "answer": "x", "params": {"strict_syntax": false, "cases": [{"answer": "a", "feedback": "case 0 feedback"}, {"answer": "b", "feedback": "case 1 feedback", "mark": 1}]}}`, incorrectResult),
				handle("eval", `{"response": "b", "answer": "a", "params": {"strict_syntax": false, "cases": [{"answer": "a", "feedback": "case 0 feedback"}, {"answer": "b", "feedback": "case 1 feedback", "mark": 1}]}}`, `{"is_correct": false, "feedback": "no"}`),
				handle("eval", `{"response": "b", "answer": "b", "params": {"strict_syntax": false, "cases": [{"answer": "a", "feedback": "case 0 feedback"}, {"answer": "b", "feedback": "case 1 feedback", "mark": 1}]}}`, `{"is_correct": true, "feedback": "yes"}`),
			},
			Expect: legacyJSON(200, `{"command": "eval", "result": {"is_correct": true, "feedback": "case 1 feedback", "matched_case": 1}}`),
		},
		{
			Name:        "cases-not-applied-to-preview",
			Description: "Cases only apply to eval, never preview.",
			Request:     post("/", `{"response": "x", "params": {"cases": [{"answer": "a", "feedback": "case 0 feedback"}, {"answer": "b", "feedback": "case 1 feedback", "mark": 1}]}}`, "command", "preview"),
			Worker: []Call{
				handle("preview", "", `{"preview": {"latex": "x"}}`),
			},
			Expect: legacyJSON(200, `{"command": "preview", "result": {"preview": {"latex": "x"}}}`),
		},
		{
			Name:        "cases-override-eval-feedback",
			Description: "override_eval_feedback appends the case evaluation's feedback; case params are merged over the top-level ones; mark 0 keeps it incorrect.",
			Request:     post("/", `{"response": "a", "answer": "x", "params": {"tolerance": 1, "cases": [{"answer": "a", "feedback": "case feedback", "mark": 0, "params": {"override_eval_feedback": true, "tolerance": 2}}]}}`, "command", "eval"),
			Worker: []Call{
				handle("eval", `{"response": "a", "answer": "x", "params": {"tolerance": 1, "cases": [{"answer": "a", "feedback": "case feedback", "mark": 0, "params": {"override_eval_feedback": true, "tolerance": 2}}]}}`, incorrectResult),
				handle("eval", `{"response": "a", "answer": "a", "params": {"tolerance": 2, "override_eval_feedback": true, "cases": [{"answer": "a", "feedback": "case feedback", "mark": 0, "params": {"override_eval_feedback": true, "tolerance": 2}}]}}`, `{"is_correct": true, "feedback": "matches a"}`),
			},
			Expect: legacyJSON(200, `{"command": "eval", "result": {"is_correct": false, "feedback": "case feedback<br />matches a", "matched_case": 0}}`),
		},
		{
			Name:        "cases-skipped-when-correct",
			Description: "Cases are not evaluated when the function already says correct.",
			Request:     post("/", `{"response": "x", "answer": "x", "params": {"cases": [{"answer": "a", "feedback": "case 0 feedback"}, {"answer": "b", "feedback": "case 1 feedback", "mark": 1}]}}`, "command", "eval"),
			Worker: []Call{
				handle("eval", `{"response": "x", "answer": "x", "params": {"cases": [{"answer": "a", "feedback": "case 0 feedback"}, {"answer": "b", "feedback": "case 1 feedback", "mark": 1}]}}`, correctResult),
			},
			Expect: legacyJSON(200, correctEnvelope),
		},
		{
			Name:        "cases-warning-no-match",
			Description: "A case missing its feedback is skipped with a warning; when no case matches, the original result stays.",
			Request:     post("/", `{"response": "c", "answer": "x", "params": {"cases": [{"answer": "a"}, {"answer": "b", "feedback": "case 1 feedback"}]}}`, "command", "eval"),
			Worker: []Call{
				handle("eval", `{"response": "c", "answer": "x", "params": {"cases": [{"answer": "a"}, {"answer": "b", "feedback": "case 1 feedback"}]}}`, incorrectResult),
				handle("eval", `{"response": "c", "answer": "b", "params": {"cases": [{"answer": "a"}, {"answer": "b", "feedback": "case 1 feedback"}]}}`, `{"is_correct": false, "feedback": "no"}`),
			},
			Expect: legacyJSON(200, `{"command": "eval", "result": {"is_correct": false, "feedback": "Incorrect", "warnings": [{"message": "Missing feedback field", "case": 0}]}}`),
		},
		{
			Name:        "docs-command-rejected",
			Description: "command: docs is not a known command, so it is rejected before the worker is called.",
			Request:     post("/", `{}`, "command", "docs"),
			Expect:      legacyJSON(400, `{"error": {"message": "invalid command"}}`),
		},
		{
			Name:        "eval-command-header-case-insensitive",
			Description: "The command header value is matched case-insensitively.",
			Request:     post("/", legacyEvalBody, "command", "EVAL"),
			Worker: []Call{
				handle("eval", legacyEvalBody, correctResult),
			},
			Expect: legacyJSON(200, correctEnvelope),
		},
		{
			Name:        "eval-command-header",
			Description: "command: eval sends the body to the worker unchanged and returns its envelope as-is.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handle("eval", legacyEvalBody, correctResult),
			},
			Expect: legacyJSON(200, correctEnvelope),
		},
		{
			Name:        "eval-default-command",
			Description: "No command header falls back to eval.",
			Request:     post("/", legacyEvalBody),
			Worker: []Call{
				handle("eval", legacyEvalBody, correctResult),
			},
			Expect: legacyJSON(200, correctEnvelope),
		},
		{
			Name:        "eval-extra-result-fields",
			Description: "Extra result fields from the function pass through untouched.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handle("eval", "", `{"is_correct": false, "feedback": "Nope", "response_latex": "x^{2}", "tags": ["sign"]}`),
			},
			Expect: legacyJSON(200, `{"command": "eval", "result": {"is_correct": false, "feedback": "Nope", "response_latex": "x^{2}", "tags": ["sign"]}}`),
		},
		{
			Name:        "eval-prefixed-path",
			Description: "API Gateway forwards the function-name prefix; any path not ending in a µEd route is legacy.",
			Request:     post("/compareExpressions-staging/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handle("eval", legacyEvalBody, correctResult),
			},
			Expect: legacyJSON(200, correctEnvelope),
		},
		{
			Name:        "function-timeout-424",
			Description: "A worker that does not answer in time returns 424 FUNCTION_TIMEOUT.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handleErr("eval", "function_timeout", "evaluation function timed out"),
			},
			Expect: legacyJSON(424, `{"error": {"message": "evaluation function timed out", "code": "FUNCTION_TIMEOUT", "retryable": true}}`),
		},
		{
			Name:        "healthcheck",
			Description: "command: healthcheck returns the worker's test summary.",
			Request:     post("/", `{}`, "command", "healthcheck"),
			Worker: []Call{
				handle("healthcheck", `{}`, healthPassed),
			},
			Expect: legacyJSON(200, `{"command": "healthcheck", "result": {"tests_passed": true, "successes": [], "failures": [], "errors": []}}`),
		},
		{
			Name:        "invalid-json",
			Description: "A body that is not JSON returns 500.",
			Request:     post("/", `{not json`, "command", "eval"),
			Expect:      Expect{Status: 500, Headers: map[string]string{"Content-Type": "application/json"}, BodyContains: "invalid character"},
		},
		{
			Name:        "invalid-submission-422",
			Description: "An invalid-submission worker error returns 422 with only the function's message.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handleErr("eval", "invalid_submission", "Failed to parse SymPy expression: A/(w*"),
			},
			Expect: legacyJSON(422, `{"error": {"message": "Failed to parse SymPy expression: A/(w*"}}`),
		},
		{
			Name:        "method-get-rejected",
			Description: "Legacy requests must be POST.",
			Request:     get("/", "Content-Type", "application/json", "command", "eval"),
			Expect:      legacyJSON(405, `{"error": {"message": "invalid method"}}`),
		},
		{
			Name:        "mued-body-on-legacy-route",
			Description: "A µEd-shaped body sent to the legacy route stays on the legacy path and fails the legacy schema.",
			Request:     post("/", `{"submission": {"type": "MATH", "content": {"expression": "x"}}}`, "command", "eval"),
			Expect:      legacyJSON(422, `{"error": {"message": "request validation error", "fields": {"(root)": ["response is required", "answer is required", "Additional property submission is not allowed"]}}}`),
		},
		{
			Name:        "preview",
			Description: "command: preview forwards {response, params} and returns the preview envelope.",
			Request:     post("/", `{"response": "x^2", "params": {}}`, "command", "preview"),
			Worker: []Call{
				handle("preview", `{"response": "x^2", "params": {}}`, `{"preview": {"latex": "x^{2}", "sympy": "x**2"}}`),
			},
			Expect: legacyJSON(200, `{"command": "preview", "result": {"preview": {"latex": "x^{2}", "sympy": "x**2"}}}`),
		},
		{
			Name:        "request-schema-invalid",
			Description: "A body that fails the legacy request schema returns 422 with per-field errors, without calling the worker.",
			Request:     post("/", `{"answer": "x"}`, "command", "eval"),
			Expect:      legacyJSON(422, `{"error": {"message": "request validation error", "fields": {"(root)": ["response is required"]}}}`),
		},
		{
			Name:        "upstream-timeout-424",
			Description: "An upstream timeout returns 424 with a retryable code.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handleErr("eval", "upstream_timeout", "LLM did not answer in time"),
			},
			Expect: legacyJSON(424, `{"error": {"message": "LLM did not answer in time", "code": "UPSTREAM_TIMEOUT", "retryable": true}}`),
		},
		{
			Name:        "upstream-unavailable-424",
			Description: "An unavailable upstream returns 424 with a retryable code.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handleErr("eval", "upstream_unavailable", "LLM refused the request"),
			},
			Expect: legacyJSON(424, `{"error": {"message": "LLM refused the request", "code": "UPSTREAM_UNAVAILABLE", "retryable": true}}`),
		},
		{
			Name:        "worker-error-500",
			Description: "Any other worker error returns 500 with its message.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				handleErr("eval", "generic", "worker crashed"),
			},
			Expect: legacyJSON(500, `{"error": {"message": "worker crashed"}}`),
		},
		{
			Name:        "worker-error-envelope-500",
			Description: "A worker response with an error and no result returns 500 with the worker's message.",
			Request:     post("/", legacyEvalBody, "command", "eval"),
			Worker: []Call{
				Call{Command: "eval", Response: `{"error": {"message": "evaluation function raised"}}`},
			},
			Expect: legacyJSON(500, `{"error": {"message": "evaluation function raised"}}`),
		},
	}
}
