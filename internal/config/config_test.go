package config

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"NoSunToday/internal/logger"

	"github.com/knadh/koanf/providers/confmap"
)

type errProvider struct{}

func (errProvider) ReadBytes() ([]byte, error)    { return nil, errors.New("etcd caído") }
func (errProvider) Read() (map[string]any, error) { return nil, errors.New("etcd caído") }

func TestLoadPrecedencia(t *testing.T) {
	remoto := confmap.Provider(map[string]any{
		"log_level":  "warn",
		"datos_path": "data/granada.json",
	}, ".")

	t.Setenv("NOSUNTODAY_LOG_LEVEL", "debug")

	cfg, err := load(remoto, nil, logger.NoOpLogger{})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("env debía ganar a remoto: obtuve %s", cfg.LogLevel)
	}
	if cfg.DatosPath != "data/granada.json" {
		t.Errorf("remoto debía ganar a default: obtuve %s", cfg.DatosPath)
	}
	if cfg.LogFile != "logs/nosuntoday.log" {
		t.Errorf("default debía mantenerse: obtuve %s", cfg.LogFile)
	}
}

func TestLoadFallbackSiFallaEtcd(t *testing.T) {
	var buf bytes.Buffer
	log := logger.NewSlogLogger(&buf, slog.LevelWarn)
	t.Setenv("NOSUNTODAY_LOG_LEVEL", "error")

	cfg, err := load(errProvider{}, nil, log)
	if err != nil {
		t.Fatalf("no debería fallar con fallback: %v", err)
	}
	if cfg.LogLevel != "error" || !strings.Contains(buf.String(), "fallback") {
		t.Errorf("fallback o log incorrecto: cfg=%+v, log=%s", cfg, buf.String())
	}
}

func TestLoadValidacion(t *testing.T) {
	casos := []struct {
		nombre string
		clave  string
		valor  string
	}{
		{"log_level_invalido", "NOSUNTODAY_LOG_LEVEL", "trace"},
		{"log_file_vacio", "NOSUNTODAY_LOG_FILE", "   "},
		{"datos_path_vacio", "NOSUNTODAY_DATOS_PATH", "   "},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			t.Setenv(tc.clave, tc.valor)
			if _, err := load(nil, nil, logger.NoOpLogger{}); err == nil {
				t.Errorf("se esperaba error de validación para %s", tc.nombre)
			}
		})
	}
}