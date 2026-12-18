package server_test

import (
	"bytes"
	"context"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/lambda-feedback/shimmy/internal/contracttest"
	"github.com/lambda-feedback/shimmy/internal/server"
)

// standaloneStack serves requests through server.NewHttpServer: the same
// handler chain `shimmy serve` exposes.
var standaloneStack = contracttest.Stack{
	Name: "standalone",
	Send: func(t *testing.T, handlers []*server.HttpHandler, req contracttest.HTTPRequest) contracttest.HTTPResponse {
		spec, err := server.LoadOpenAPISpec()
		require.NoError(t, err)

		srv, err := server.NewHttpServer(server.HttpServerParams{
			Context:  context.Background(),
			Config:   server.HttpConfig{},
			Spec:     spec,
			Handlers: handlers,
			Logger:   zap.NewNop(),
		})
		require.NoError(t, err)

		r := httptest.NewRequest(req.Method, req.Path, bytes.NewReader(req.Body))
		r.Header = req.Header.Clone()
		w := httptest.NewRecorder()
		srv.HandlerForTest().ServeHTTP(w, r)

		return contracttest.HTTPResponse{Status: w.Code, Header: w.Header(), Body: w.Body.Bytes()}
	},
}

func TestContractLegacy_Standalone(t *testing.T) {
	contracttest.Run(t, standaloneStack, contracttest.LegacyCases())
}

func TestContractMuEdV010_Standalone(t *testing.T) {
	contracttest.Run(t, standaloneStack, contracttest.MuEdV010Cases())
}
