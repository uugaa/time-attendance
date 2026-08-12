// Package api нь Fiber серверийн амьдралын мөчлөг, оролтын шалгалт,
// panic-аас хамгаалалтыг хариуцна. Route ТОДОРХОЙЛОХГҮЙ — тэр нь handler-ын ажил.
package api

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"go.uber.org/zap"

	"github.com/davaabat/time-attendance/backend/pkg/conf"
	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// Server — Fiber апп ба /api/v1 бүлэг.
type Server struct {
	App    *fiber.App
	Router fiber.Router // /api/v1
	Gjwt   *auth.GJWT
	Config *conf.Configuration

	checks []healthCheck
}

type healthCheck struct {
	name  string
	check func(ctx context.Context) error
}

// NewServer — дундын middleware-ийг холбож /api/v1 бүлгийг үүсгэнэ.
func NewServer(app *fiber.App, gjwt *auth.GJWT, config *conf.Configuration) (*Server, error) {
	if app == nil {
		app = fiber.New()
	}

	app.Use(requestid.New())
	app.Use(recover.New(recover.Config{EnableStackTrace: true}))
	app.Use(accessLog())

	// Credentials-тэй үед wildcard хориотой — origin-уудыг тодорхой заана (§42).
	app.Use(cors.New(cors.Config{
		AllowOrigins:     config.AllowOrigins(),
		AllowMethods:     []string{fiber.MethodGet, fiber.MethodPost, fiber.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           3600,
	}))

	s := &Server{App: app, Gjwt: gjwt, Config: config}
	s.registerSystemRoutes()
	s.Router = app.Group("/api/v1")
	return s, nil
}

// AddHealthCheck — /ready-д шалгагдах хамаарал нэмнэ (§48).
func (s *Server) AddHealthCheck(name string, check func(ctx context.Context) error) {
	s.checks = append(s.checks, healthCheck{name: name, check: check})
}

// registerSystemRoutes — /health, /ready. Эдгээр нь /api/v1-ээс ГАДНА.
func (s *Server) registerSystemRoutes() {
	s.App.Get("/health", func(c fiber.Ctx) error {
		return util.Resolve(c, nil, new(util.ResponseWrapper).SuccessWithParams(fiber.Map{
			"status": "ok",
			"time":   util.NowUTC(),
			"build":  conf.Build,
		}))
	})

	s.App.Get("/ready", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		results := make(map[string]string, len(s.checks))
		ready := true
		for _, hc := range s.checks {
			if err := hc.check(ctx); err != nil {
				results[hc.name] = "fail: " + err.Error()
				ready = false
				continue
			}
			results[hc.name] = "ok"
		}
		if !ready {
			resp := new(util.ResponseWrapper).ErrorWithMessage("систем бэлэн биш байна")
			resp.Code = fiber.StatusServiceUnavailable
			resp.Result = results
			return util.Resolve(c, nil, resp)
		}
		return util.Resolve(c, nil, new(util.ResponseWrapper).SuccessWithParams(results))
	})
}

// Shutdown — идэвхтэй хүсэлтүүдийг дуусгаад хаана.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.App.ShutdownWithContext(ctx)
}

// ErrorHandler — Fiber-ийн дотоод алдааг нэгдсэн хэлбэрт оруулна.
// `fiber.New(fiber.Config{ErrorHandler: api.ErrorHandler})` гэж холбоно.
func ErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := util.MSG_SERVER_ERROR

	var fe *fiber.Error
	if e, ok := err.(*fiber.Error); ok {
		fe = e
		code = fe.Code
		switch {
		case code == fiber.StatusNotFound:
			message = "хаяг олдсонгүй"
		case code == fiber.StatusRequestEntityTooLarge:
			message = "илгээсэн өгөгдөл хэт том байна"
		case code < fiber.StatusInternalServerError:
			message = fe.Message
		}
	}

	if code >= fiber.StatusInternalServerError {
		zap.L().Error("боловсруулагдаагүй алдаа",
			zap.Error(err),
			zap.String("path", c.Path()),
			zap.String("request_id", RequestID(c)),
		)
	}
	resp := new(util.ResponseWrapper).ErrorWithMessage(message)
	resp.Code = code
	return util.Resolve(c, nil, resp)
}

// RequestID — тухайн хүсэлтийн танигч (лог мөрөнд залгана, §48).
func RequestID(c fiber.Ctx) string { return c.Get(fiber.HeaderXRequestID) }

// accessLog — хүсэлт бүрийн үр дүнг бүтэцлэгдсэн байдлаар логлоно (§48).
func accessLog() fiber.Handler {
	return func(c fiber.Ctx) error {
		switch c.Path() {
		case "/health", "/ready", "/metrics":
			return c.Next() // шуугиан үүсгэнэ — логлохгүй
		}
		start := time.Now()
		err := c.Next()
		zap.L().Info("http",
			zap.String("request_id", RequestID(c)),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("took", time.Since(start)),
			zap.String("ip", c.IP()),
		)
		return err
	}
}
