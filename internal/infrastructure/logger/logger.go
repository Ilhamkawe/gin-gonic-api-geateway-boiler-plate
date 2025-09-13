package logger

import (
	"crowdfunding-gateway/internal/config"
	"io"
	"os"

	"github.com/sirupsen/logrus"
)

// Logger wraps logrus logger
type Logger struct {
	*logrus.Logger
}

// NewLogger creates a new logger instance
func NewLogger(config *config.Config) *Logger {
	logger := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(config.Logging.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Set log format
	if config.Logging.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	}

	// Set output
	if config.IsProduction() {
		logger.SetOutput(os.Stdout)
	} else {
		logger.SetOutput(os.Stdout)
	}

	return &Logger{Logger: logger}
}

// WithField adds a field to the logger
func (l *Logger) WithField(key string, value interface{}) *logrus.Entry {
	return l.Logger.WithField(key, value)
}

// WithFields adds multiple fields to the logger
func (l *Logger) WithFields(fields logrus.Fields) *logrus.Entry {
	return l.Logger.WithFields(fields)
}

// WithError adds an error field to the logger
func (l *Logger) WithError(err error) *logrus.Entry {
	return l.Logger.WithError(err)
}

// RequestLogger creates a logger entry for HTTP requests
func (l *Logger) RequestLogger(method, path, clientIP string, statusCode int, latency string) *logrus.Entry {
	return l.WithFields(logrus.Fields{
		"type":        "request",
		"method":      method,
		"path":        path,
		"client_ip":   clientIP,
		"status_code": statusCode,
		"latency":     latency,
	})
}

// DatabaseLogger creates a logger entry for database operations
func (l *Logger) DatabaseLogger(operation, table string, duration string) *logrus.Entry {
	return l.WithFields(logrus.Fields{
		"type":      "database",
		"operation": operation,
		"table":     table,
		"duration":  duration,
	})
}

// ErrorLogger creates a logger entry for errors
func (l *Logger) ErrorLogger(component, operation string, err error) *logrus.Entry {
	return l.WithFields(logrus.Fields{
		"type":      "error",
		"component": component,
		"operation": operation,
	}).WithError(err)
}

// BusinessLogger creates a logger entry for business logic events
func (l *Logger) BusinessLogger(event, entityType string, entityID interface{}) *logrus.Entry {
	return l.WithFields(logrus.Fields{
		"type":        "business",
		"event":       event,
		"entity_type": entityType,
		"entity_id":   entityID,
	})
}

// SecurityLogger creates a logger entry for security events
func (l *Logger) SecurityLogger(event, userID, clientIP string) *logrus.Entry {
	return l.WithFields(logrus.Fields{
		"type":      "security",
		"event":     event,
		"user_id":   userID,
		"client_ip": clientIP,
	})
}

// PerformanceLogger creates a logger entry for performance monitoring
func (l *Logger) PerformanceLogger(component, operation string, duration string, success bool) *logrus.Entry {
	return l.WithFields(logrus.Fields{
		"type":      "performance",
		"component": component,
		"operation": operation,
		"duration":  duration,
		"success":   success,
	})
}

// SetOutput sets the logger output
func (l *Logger) SetOutput(output io.Writer) {
	l.Logger.SetOutput(output)
}

// SetLevel sets the logger level
func (l *Logger) SetLevel(level logrus.Level) {
	l.Logger.SetLevel(level)
}
