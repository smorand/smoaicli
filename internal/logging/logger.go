// Package logging provides structured logging using zerolog.
package logging

import (
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/rs/zerolog"
)

// Logger wraps zerolog.Logger with convenience methods.
type Logger struct {
	zerolog.Logger
}

// New creates a new Logger with the specified level.
func New(level zerolog.Level) *Logger {
	output := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
		NoColor:    false,
	}

	logger := zerolog.New(output).
		Level(level).
		With().
		Timestamp().
		Caller().
		Logger()

	return &Logger{Logger: logger}
}

// NewWithWriter creates a new Logger writing to the specified writer.
func NewWithWriter(w io.Writer, level zerolog.Level) *Logger {
	logger := zerolog.New(w).
		Level(level).
		With().
		Timestamp().
		Logger()

	return &Logger{Logger: logger}
}

// NewWithFile creates a new Logger writing to both stderr (console) and a file.
// Returns the logger and the file handle (caller should close the file on exit).
func NewWithFile(filePath string, level zerolog.Level) (*Logger, *os.File, error) {
	// Create the directory if it doesn't exist
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, nil, err
	}

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, nil, err
	}

	// Console writer for stderr
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
		NoColor:    false,
	}

	// Multi-writer to write to both console and file
	multi := io.MultiWriter(consoleWriter, file)

	logger := zerolog.New(multi).
		Level(level).
		With().
		Timestamp().
		Caller().
		Logger()

	return &Logger{Logger: logger}, file, nil
}

// WithComponent returns a logger with a component field.
func (l *Logger) WithComponent(component string) *Logger {
	return &Logger{
		Logger: l.Logger.With().Str("component", component).Logger(),
	}
}

// WithSession returns a logger with a session field.
func (l *Logger) WithSession(sessionID string) *Logger {
	return &Logger{
		Logger: l.Logger.With().Str("session_id", sessionID).Logger(),
	}
}

// WithTool returns a logger with a tool field.
func (l *Logger) WithTool(toolName string) *Logger {
	return &Logger{
		Logger: l.Logger.With().Str("tool", toolName).Logger(),
	}
}

// Nop returns a no-op logger.
func Nop() *Logger {
	return &Logger{Logger: zerolog.Nop()}
}

// EnableFileLogging adds file output to an existing logger.
// Returns the file handle (caller should close the file on exit).
func (l *Logger) EnableFileLogging(filePath string) (*os.File, error) {
	// Create the directory if it doesn't exist
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}

	// Console writer for stderr
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stderr,
		TimeFormat: time.RFC3339,
		NoColor:    false,
	}

	// Multi-writer to write to both console and file
	multi := io.MultiWriter(consoleWriter, file)

	// Update the logger's output
	l.Logger = l.Logger.Output(multi)

	return file, nil
}
