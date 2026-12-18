package contracttest

import (
	"testing"

	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"go.uber.org/zap"

	"github.com/lambda-feedback/shimmy/config"
	"github.com/lambda-feedback/shimmy/handler"
	"github.com/lambda-feedback/shimmy/internal/server"
	"github.com/lambda-feedback/shimmy/runtime"
)

// Routes builds every HTTP route shimmy registers, through the real
// handler.Module() and runtime.NewRuntimeHandler wiring, backed by rt instead
// of a worker process. authKey sets AUTH_KEY ("" disables auth).
func Routes(t testing.TB, rt runtime.Runtime, authKey string) []*server.HttpHandler {
	t.Helper()

	type routes struct {
		fx.In
		Handlers []*server.HttpHandler `group:"handlers"`
	}

	var got []*server.HttpHandler
	app := fxtest.New(t,
		fx.NopLogger,
		fx.Supply(fx.Annotate(rt, fx.As(new(runtime.Runtime)))),
		fx.Supply(config.Config{Auth: config.AuthConfig{Key: authKey}}),
		fx.Supply(zap.NewNop()),
		fx.Provide(runtime.NewRuntimeHandler),
		handler.Module(),
		fx.Invoke(func(r routes) { got = r.Handlers }),
	)
	app.RequireStart()
	t.Cleanup(app.RequireStop)

	return got
}
