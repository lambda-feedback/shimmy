package lambda

import (
	"context"
	"encoding/base64"
	"net/http"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/lambda-feedback/shimmy/internal/contracttest"
	"github.com/lambda-feedback/shimmy/internal/server"
)

// proxyFor builds the real Lambda handler for the given proxy source and
// returns its event proxy function.
func proxyFor(t *testing.T, source ProxySource, handlers []*server.HttpHandler) any {
	h := NewLambdaHandler(LambdaHandlerParams{
		Config:   Config{ProxySource: source},
		Handlers: handlers,
		Context:  context.Background(),
		Logger:   zap.NewNop(),
	})
	t.Cleanup(h.Shutdown)
	fn, err := h.getProxyFunction()
	require.NoError(t, err)
	return fn
}

func singleValueHeaders(h http.Header) map[string]string {
	out := make(map[string]string, len(h))
	for k := range h {
		out[k] = h.Get(k)
	}
	return out
}

func responseBody(t *testing.T, body string, base64Encoded bool) []byte {
	if !base64Encoded {
		return []byte(body)
	}
	b, err := base64.StdEncoding.DecodeString(body)
	require.NoError(t, err)
	return b
}

var apiGatewayV2Stack = contracttest.Stack{
	Name: "lambda-apigw-v2",
	Send: func(t *testing.T, handlers []*server.HttpHandler, req contracttest.HTTPRequest) contracttest.HTTPResponse {
		fn := proxyFor(t, ProxySourceApiGatewayV2, handlers).(func(context.Context, events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error))

		event := events.APIGatewayV2HTTPRequest{
			Version: "2.0",
			RawPath: req.Path,
			Headers: singleValueHeaders(req.Header),
			Body:    string(req.Body),
		}
		event.RequestContext.HTTP.Method = req.Method
		event.RequestContext.HTTP.Path = req.Path

		resp, err := fn(context.Background(), event)
		require.NoError(t, err)

		header := http.Header{}
		for k, v := range resp.Headers {
			header.Set(k, v)
		}
		for k, vs := range resp.MultiValueHeaders {
			header[http.CanonicalHeaderKey(k)] = vs
		}
		return contracttest.HTTPResponse{
			Status: resp.StatusCode,
			Header: header,
			Body:   responseBody(t, resp.Body, resp.IsBase64Encoded),
		}
	},
}

var apiGatewayV1Stack = contracttest.Stack{
	Name: "lambda-apigw-v1",
	Send: func(t *testing.T, handlers []*server.HttpHandler, req contracttest.HTTPRequest) contracttest.HTTPResponse {
		fn := proxyFor(t, ProxySourceApiGatewayV1, handlers).(func(context.Context, events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error))

		resp, err := fn(context.Background(), events.APIGatewayProxyRequest{
			HTTPMethod:        req.Method,
			Path:              req.Path,
			MultiValueHeaders: req.Header,
			Body:              string(req.Body),
		})
		require.NoError(t, err)

		header := http.Header{}
		for k, v := range resp.Headers {
			header.Set(k, v)
		}
		for k, vs := range resp.MultiValueHeaders {
			header[http.CanonicalHeaderKey(k)] = vs
		}
		return contracttest.HTTPResponse{
			Status: resp.StatusCode,
			Header: header,
			Body:   responseBody(t, resp.Body, resp.IsBase64Encoded),
		}
	},
}

func TestContractLegacy_Lambda(t *testing.T) {
	cases := contracttest.LegacyCases()
	for _, stack := range []contracttest.Stack{apiGatewayV2Stack, apiGatewayV1Stack} {
		t.Run(stack.Name, func(t *testing.T) { contracttest.Run(t, stack, cases) })
	}
}

func TestContractMuEdV010_Lambda(t *testing.T) {
	cases := contracttest.MuEdV010Cases()
	for _, stack := range []contracttest.Stack{apiGatewayV2Stack, apiGatewayV1Stack} {
		t.Run(stack.Name, func(t *testing.T) { contracttest.Run(t, stack, cases) })
	}
}
