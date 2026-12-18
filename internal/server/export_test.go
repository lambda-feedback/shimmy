package server

import "net/http"

// HandlerForTest exposes the composed handler chain (OpenAPI middleware, path
// normalisation and mux) that the server serves, so contract tests can drive
// the exact standalone stack without opening a socket.
func (s *HttpServer) HandlerForTest() http.Handler {
	return s.server.Handler
}
