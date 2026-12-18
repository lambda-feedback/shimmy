package contracttest

// Helpers that keep the case tables short. Bodies, worker data and worker
// results are raw JSON strings.

const jsonContentType = "application/json"

// Bodies shared by many cases.
const (
	// legacyEvalBody is a valid legacy eval request.
	legacyEvalBody = `{"response": "x^2", "answer": "x**2", "params": {"strict_syntax": false}}`
	// correctResult is a correct eval result with feedback.
	correctResult = `{"is_correct": true, "feedback": "Correct"}`
	// correctEnvelope is the legacy reply for correctResult.
	correctEnvelope = `{"command": "eval", "result": {"is_correct": true, "feedback": "Correct"}}`
	// incorrectResult is an incorrect eval result.
	incorrectResult = `{"is_correct": false, "feedback": "Incorrect"}`
	// isCorrect is the smallest correct eval result.
	isCorrect = `{"is_correct": true}`
	// healthPassed is a passing healthcheck result.
	healthPassed = `{"tests_passed": true, "successes": [], "failures": [], "errors": []}`
	// muEdMathEval is a valid µEd 0.1.0 MATH evaluate request.
	muEdMathEval = `{"submission": {"type": "MATH", "content": {"expression": "x"}}, "task": {"title": "Evaluation Task", "referenceSolution": {"expression": "x"}}}`
	// muEdAwardedOne is the µEd 0.1.0 feedback for isCorrect.
	muEdAwardedOne = `[{"responseLatex": null, "responseSimplified": null, "awardedPoints": 1}]`
	// helloChat is a minimal µEd chat request.
	helloChat = `{"messages": [{"role": "USER", "content": "hello"}]}`
)

// pairs turns "key", "value", ... into a header map.
func pairs(kv ...string) map[string]string {
	if len(kv)%2 != 0 {
		panic("contracttest: odd number of header key/value arguments")
	}
	m := make(map[string]string, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return m
}

// post is a JSON POST; extra headers are given as key/value pairs.
func post(path, body string, headers ...string) Request {
	h := pairs(headers...)
	h["Content-Type"] = jsonContentType
	return Request{Method: "POST", Path: path, Headers: h, Body: body}
}

// get is a GET with no body; headers are given as key/value pairs.
func get(path string, headers ...string) Request {
	return Request{Method: "GET", Path: path, Headers: pairs(headers...)}
}

// legacyJSON expects a JSON response from the legacy API.
func legacyJSON(status int, body string) Expect {
	return Expect{Status: status, Headers: pairs("Content-Type", jsonContentType), Body: body}
}

// muEd expects a JSON response stamped with µEd version 0.1.0.
func muEd(status int, body string) Expect {
	return Expect{Status: status, Headers: pairs("Content-Type", jsonContentType, "X-Api-Version", "0.1.0"), Body: body}
}

// plainText expects a response whose body contains the given text, without
// asserting headers (http.Error replies such as 401 and 405).
func plainText(status int, contains string) Expect {
	return Expect{Status: status, BodyContains: contains}
}

// middlewareText expects a plain-text rejection from the standalone OpenAPI
// middleware, which never sets X-Api-Version.
func middlewareText(status int, contains string) Expect {
	return Expect{
		Status:       status,
		Headers:      pairs("Content-Type", "text/plain; charset=utf-8", "X-Api-Version", Absent),
		BodyContains: contains,
	}
}

// handle expects one worker command; data "" skips checking what was sent.
func handle(command, data, result string) Call {
	return Call{Command: command, Data: data, Result: result}
}

// handleErr expects one worker command that fails with the given error kind.
func handleErr(command, kind, message string) Call {
	return Call{Command: command, Error: &CallError{Kind: kind, Message: message}}
}

// chat expects one chat call; data "" skips checking what was sent.
func chat(data, result string) Call {
	return Call{Op: "chat", Data: data, Result: result}
}

// chatErr expects one chat call that fails with the given error kind.
func chatErr(kind, message string) Call {
	return Call{Op: "chat", Error: &CallError{Kind: kind, Message: message}}
}

// chatHealth expects one chat health call.
func chatHealth(result string) Call {
	return Call{Op: "chatHealth", Result: result}
}
