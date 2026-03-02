package api

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

const (
	apiPathPrefix             = "/api/v1"
	apiStateSuccess           = "success"
	apiStateError             = "error"
	apiCompuleParamMultiplier = "multiplier"
	apiCompuleParamThreads    = "threads"
)

var (
	Locker = sync.Mutex{}
)

// Response
type Response struct {
	State   string `json:"state"`
	Message string `json:"message,omitempty"`
	Latency string `json:"latency,omitempty"`
	Payload any    `json:"payload,omitempty"`
}

// Routes ...
type Routes struct {
	RtRoot    string
	RtLive    string
	RtReady   string
	RtCompute string
}

// NewRoutes() function ...
func NewRoutes() *Routes {
	return &Routes{
		RtRoot:    "/",
		RtLive:    "/live",
		RtReady:   "/ready",
		RtCompute: "/compute",
	}
}

// ExtendRouterWithAPI() function ...
func (a *Api) ExtendRouterWithAPI(e *echo.Echo) *echo.Echo {
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:   true,
		LogURI:      true,
		LogError:    true,
		HandleError: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			if v.Error == nil {
				a.Logger.LogAttrs(context.Background(), slog.LevelInfo, "REQUEST",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
				)
			} else {
				a.Logger.LogAttrs(context.Background(), slog.LevelError, "REQUEST_ERROR",
					slog.String("uri", v.URI),
					slog.Int("status", v.Status),
					slog.String("err", v.Error.Error()),
				)
			}
			return nil
		},
	}))

	e.Use(middleware.Recover())

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPatch, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderContentSecurityPolicy},
	}))

	var rts *Routes = NewRoutes()

	e.GET(rts.RtRoot, NotFound)
	e.GET(rts.RtReady, GetReady)
	e.GET(rts.RtLive, GetLive)

	pub := e.Group(apiPathPrefix)
	pub.GET(rts.RtCompute, GetCompute)

	return e
}

// GetCompute() function ...
func GetCompute(ctx echo.Context) error {
	Locker.Lock()
	defer Locker.Unlock()

	th := convertParamToInt(ctx.QueryParam(apiCompuleParamThreads))
	ml := convertParamToInt(ctx.QueryParam(apiCompuleParamMultiplier))

	start := time.Now()

	var wg sync.WaitGroup
	for range th {
		wg.Go(func() {
			compute(ml)
		})
	}
	wg.Wait()

	elapsed := time.Since(start)

	return ctx.JSON(http.StatusOK, Response{
		State:   apiStateSuccess,
		Message: fmt.Sprintf("Completed %d tasks", th),
		Latency: elapsed.String(),
	})
}

// GetReady() function ...
func GetReady(ctx echo.Context) error {
	Locker.Lock()
	defer Locker.Unlock()

	return ctx.JSON(http.StatusOK, Response{
		State:   apiStateSuccess,
		Message: "I'm ready",
	})
}

// GetLive() function ...
func GetLive(ctx echo.Context) error {
	Locker.Lock()
	defer Locker.Unlock()

	return ctx.JSON(http.StatusOK, Response{
		State:   apiStateSuccess,
		Message: "I'm alive",
	})
}

// NotFound() function ...
func NotFound(ctx echo.Context) error {
	Locker.Lock()
	defer Locker.Unlock()

	return ctx.JSON(http.StatusNotFound, Response{
		State:   apiStateError,
		Message: "Not Found",
	})
}

// convertParamToInt() function ...
func convertParamToInt(str string) int {
	v, e := strconv.ParseInt(str, 10, 64)
	if e != nil || v < 1 {
		return 1
	}
	return int(v)
}
