// Package log is the structured logger every layer writes through.
package log

import (
	"io"
	"os"

	"github.com/rs/zerolog"
)

const RequestIDKey = "request_id"

type Logger struct {
	core zerolog.Logger
}

func New(level string) *Logger {
	return NewWriter(os.Stdout, level)
}

func NewWriter(w io.Writer, level string) *Logger {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	zerolog.SetGlobalLevel(parseLevel(level))
	return &Logger{core: zerolog.New(w).With().Timestamp().Logger()}
}

func parseLevel(level string) zerolog.Level {
	switch level {
	case "debug":
		return zerolog.DebugLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	default:
		return zerolog.InfoLevel
	}
}

func (l *Logger) Scope(name string) *Logger {
	return &Logger{core: l.core.With().Str("scope", name).Logger()}
}

// ForRequest binds the request ID so no call site passes it by hand.
func ForRequest(logger *Logger, requestID string) *Logger {
	if logger == nil || requestID == "" {
		return logger
	}
	return &Logger{core: logger.core.With().Str(RequestIDKey, requestID).Logger()}
}

func (l *Logger) Debugw(msg string, keysAndValues ...any) {
	l.log(l.core.Debug(), msg, keysAndValues...)
}

func (l *Logger) Infow(
	msg string,
	keysAndValues ...any,
) {
	l.log(l.core.Info(), msg, keysAndValues...)
}

func (l *Logger) Warnw(
	msg string,
	keysAndValues ...any,
) {
	l.log(l.core.Warn(), msg, keysAndValues...)
}

func (l *Logger) Errorw(msg string, keysAndValues ...any) {
	l.log(l.core.Error(), msg, keysAndValues...)
}

func (l *Logger) log(event *zerolog.Event, msg string, keysAndValues ...any) {
	for index := 0; index+1 < len(keysAndValues); index += 2 {
		key, ok := keysAndValues[index].(string)
		if !ok {
			continue
		}
		if err, ok := keysAndValues[index+1].(error); ok {
			event.Str(key, err.Error())
			continue
		}
		event.Interface(key, keysAndValues[index+1])
	}
	event.Msg(msg)
}
