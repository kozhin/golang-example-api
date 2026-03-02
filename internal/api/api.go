package api

import (
	"context"
	"log/slog"
	"os"

	"github.com/labstack/echo/v4"
)

// Api ...
type Api struct {
	Conf   *Config
	Echo   *echo.Echo
	Logger *slog.Logger
}

// New() function ...
func New(cfg *Config) *Api {
	return &Api{
		Conf: cfg,
		Echo: echo.New(),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: cfg.SetLogLevel(),
		})),
	}
}

// Start() function ...
func (a *Api) Start() error {
	a.Echo.HideBanner = true
	a.Echo.HidePort = true
	a.Echo = a.ExtendRouterWithAPI(a.Echo)

	a.Logger.Info("CONFIG",
		slog.String("log level", a.Conf.LogLevel),
		slog.String("environment", a.Conf.Env),
		slog.String("hash", a.Conf.Secret),
	)

	return a.Echo.Start(":" + a.Conf.Port)
}

// Stop() function ...
func (a *Api) Stop(ctx context.Context) error {
	if e := a.Echo.Shutdown(ctx); e != nil {
		return e
	}
	return nil
}
