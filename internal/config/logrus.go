package config

import (
	"os"
	"time"

	"github.com/IhsanJati/go-fiber-todo-api/internal/auth"
	"github.com/IhsanJati/go-fiber-todo-api/internal/logctx"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type contextHook struct {
	fields logrus.Fields
}

func (h *contextHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *contextHook) Fire(e *logrus.Entry) error {
	for k, v := range h.fields {
		if _, ok := e.Data[k]; !ok {
			e.Data[k] = v
		}
	}
	if e.Context != nil {
		if userID := auth.UserID(e.Context); userID != 0 {
			e.Data["user_id"] = userID
		}

		if requestID := logctx.RequestID(e.Context); requestID != "" {
			e.Data["request_id"] = requestID
		}
	}
	return nil
}

func NewLogger(v *viper.Viper) *logrus.Logger {
	log := logrus.New()

	level, err := logrus.ParseLevel(v.GetString("log.level"))
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)
	log.SetOutput(os.Stdout)
	log.SetFormatter(&logrus.JSONFormatter{TimestampFormat: time.RFC3339Nano})
	log.AddHook(&contextHook{fields: logrus.Fields{
		"app": v.GetString("app.name"),
		"env": v.GetString("app.env"),
	}})

	return log
}
