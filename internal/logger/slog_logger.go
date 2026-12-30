package logger

import (
    "errors"
    "io"
    "log/slog"
    "os"
    "path/filepath"
    "strings"
)

type SlogLogger struct {
    logger *slog.Logger
}

var _ Logger = (*SlogLogger)(nil)

func ParseLevel(levelStr string) (slog.Level, error) {
    var lvl slog.Level
    if err := lvl.UnmarshalText([]byte(strings.TrimSpace(levelStr))); err != nil {
        return 0, err
    }
    return lvl, nil
}

func NewSlogLogger(w io.Writer, level slog.Level) *SlogLogger {
    handler := slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level})
    return &SlogLogger{logger: slog.New(handler)}
}

func NewFileLogger(path string, levelStr string) (*SlogLogger, *os.File, error) {
    if strings.TrimSpace(path) == "" {
        return nil, nil, errors.New("la ruta del fichero de log no puede estar vacía")
    }

    lvl, err := ParseLevel(levelStr)
    if err != nil {
        return nil, nil, err
    }

    if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
        return nil, nil, err
    }

    file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
    if err != nil {
        return nil, nil, err
    }

    return NewSlogLogger(file, lvl), file, nil
}

func (s *SlogLogger) Debug(msg string, args ...any) { s.logger.Debug(msg, args...) }
func (s *SlogLogger) Info(msg string, args ...any)  { s.logger.Info(msg, args...) }
func (s *SlogLogger) Warn(msg string, args ...any)  { s.logger.Warn(msg, args...) }
func (s *SlogLogger) Error(msg string, args ...any) { s.logger.Error(msg, args...) }