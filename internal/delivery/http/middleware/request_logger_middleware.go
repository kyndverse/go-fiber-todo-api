package middleware

import (
	"time"

	"github.com/IhsanJati/go-fiber-todo-api/internal/logctx"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/sirupsen/logrus"
)

type RequestLoggerMiddleware struct {
	Log *logrus.Logger
}

func NewRequestLoggerMiddleware(log *logrus.Logger) *RequestLoggerMiddleware {
	return &RequestLoggerMiddleware{
		Log: log,
	}
}

func (m *RequestLoggerMiddleware) Logger(c fiber.Ctx) error {
	start := time.Now()
	reqID := requestid.FromContext(c)
	c.SetContext(logctx.WithRequestID(c.Context(), reqID))

	if err := c.Next(); err != nil {
		if herr := c.App().Config().ErrorHandler(c, err); herr != nil {
			_ = c.SendStatus(fiber.StatusInternalServerError)
		}
	}

	status := c.Response().StatusCode()
	entry := m.Log.WithFields(logrus.Fields{
		"request_id": reqID,
		"method":     c.Method(),
		"path":       c.Path(),
		"status":     status,
		"latency_ms": time.Since(start).Milliseconds(),
		"ip":         c.IP(),
	})

	switch {
	case status >= 500:
		entry.Error("http request")
	case status >= 400:
		entry.Warn("http request")
	default:
		entry.Info("http request")
	}
	return nil
}
