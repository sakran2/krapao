package logger

import (
	"context"
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// ContextKey สำหรับเก็บค่าใน context
type ContextKey string

const (
	RequestIDKey ContextKey = "request_id"
	UserIDKey    ContextKey = "user_id"
)

var log zerolog.Logger

// Init เริ่มต้น logger
func Init() {
	env := os.Getenv("APP_ENV")

	var output io.Writer

	if env == "production" {
		// Production: JSON format
		output = os.Stdout
	} else {
		// Development: Console format (สวยงาม อ่านง่าย)
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "2006-01-02 15:04:05",
			FormatLevel: func(i interface{}) string {
				return "[" + i.(string) + "]"
			},
		}
	}

	// ตั้งค่า log level
	logLevel := zerolog.InfoLevel
	if env == "development" || env == "" {
		logLevel = zerolog.DebugLevel
	}

	log = zerolog.New(output).
		Level(logLevel).
		With().
		Timestamp().
		Caller().
		Logger()

	log.Info().Str("env", env).Msg("Logger initialized")
}

// WithContext สร้าง logger พร้อม context
func WithContext(ctx context.Context) zerolog.Logger {
	l := log.With()

	if reqID, ok := ctx.Value(RequestIDKey).(string); ok {
		l = l.Str("request_id", reqID)
	}
	if userID, ok := ctx.Value(UserIDKey).(string); ok {
		l = l.Str("user_id", userID)
	}

	return l.Logger()
}

// WithRequestID สร้าง logger พร้อม request ID
func WithRequestID(requestID string) zerolog.Logger {
	return log.With().Str("request_id", requestID).Logger()
}

// WithUserID สร้าง logger พร้อม user ID
func WithUserID(userID string) zerolog.Logger {
	return log.With().Str("user_id", userID).Logger()
}

// Debug log ระดับ debug
func Debug() *zerolog.Event {
	return log.Debug()
}

// Info log ระดับ info
func Info() *zerolog.Event {
	return log.Info()
}

// Warn log ระดับ warning
func Warn() *zerolog.Event {
	return log.Warn()
}

// Error log ระดับ error
func Error() *zerolog.Event {
	return log.Error()
}

// Fatal log ระดับ fatal (จะ exit program)
func Fatal() *zerolog.Event {
	return log.Fatal()
}

// HTTPRequest log HTTP request
func HTTPRequest(method, path string, status int, duration time.Duration) {
	log.Info().
		Str("method", method).
		Str("path", path).
		Int("status", status).
		Dur("duration", duration).
		Msg("HTTP Request")
}

// DBQuery log database query
func DBQuery(query string, duration time.Duration, err error) {
	event := log.Debug().
		Str("query", query).
		Dur("duration", duration)

	if err != nil {
		event.Err(err).Msg("DB Query Error")
	} else {
		event.Msg("DB Query")
	}
}

// AIRequest log AI/Ollama request
func AIRequest(model string, duration time.Duration, err error) {
	event := log.Info().
		Str("model", model).
		Dur("duration", duration)

	if err != nil {
		event.Err(err).Msg("AI Request Error")
	} else {
		event.Msg("AI Request")
	}
}

// LineEvent log LINE webhook event
func LineEvent(eventType, userID, messageType string) {
	log.Info().
		Str("event_type", eventType).
		Str("user_id", userID).
		Str("message_type", messageType).
		Msg("LINE Event")
}

// Transaction log transaction
func Transaction(action string, txID uint, userID string, amount float64, txType string) {
	log.Info().
		Str("action", action).
		Uint("tx_id", txID).
		Str("user_id", userID).
		Float64("amount", amount).
		Str("type", txType).
		Msg("Transaction")
}
