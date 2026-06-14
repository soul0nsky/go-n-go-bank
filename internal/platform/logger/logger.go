// Package logger - адаптер структурного логирования поверх logrus, реализующий port.Logger.
// Ядро логирует через интерфейс и не зависит от logrus напрямую.
package logger

import (
	"github.com/sirupsen/logrus"

	"go-n-go-bank/internal/core/port"
)

type Logger struct {
	entry *logrus.Entry
}

func New(level string) *Logger {
	base := logrus.New()
	if lvl, err := logrus.ParseLevel(level); err == nil {
		base.SetLevel(lvl)
	}
	base.SetFormatter(&logrus.JSONFormatter{TimestampFormat: "2006-01-02T15:04:05Z07:00"})
	return &Logger{entry: logrus.NewEntry(base)}
}

func (l *Logger) Infof(format string, args ...any)  { l.entry.Infof(format, args...) }
func (l *Logger) Warnf(format string, args ...any)  { l.entry.Warnf(format, args...) }
func (l *Logger) Errorf(format string, args ...any) { l.entry.Errorf(format, args...) }

func (l *Logger) WithField(key string, value any) port.Logger {
	return &Logger{entry: l.entry.WithField(key, value)}
}

// Проверка соответствия порту на этапе компиляции.
var _ port.Logger = (*Logger)(nil)
