package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	casosValidos := []struct {
		entrada  string
		esperado slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"INFO", slog.LevelInfo},
		{" warn ", slog.LevelWarn},
		{"Error", slog.LevelError},
	}

	for _, tc := range casosValidos {
		t.Run("valido_"+strings.TrimSpace(tc.entrada), func(t *testing.T) {
			nivel, err := ParseLevel(tc.entrada)
			if err != nil {
				t.Fatalf("error inesperado para %q: %v", tc.entrada, err)
			}
			if nivel != tc.esperado {
				t.Errorf("obtenido %v, se esperaba %v", nivel, tc.esperado)
			}
		})
	}

	for _, invalido := range []string{"", "   ", "invalido", "trace"} {
		t.Run("invalido_"+invalido, func(t *testing.T) {
			if _, err := ParseLevel(invalido); err == nil {
				t.Errorf("se esperaba error para nivel %q", invalido)
			}
		})
	}
}

func TestNewSlogLoggerFormatoJSONYFiltrado(t *testing.T) {
	var buf bytes.Buffer
	log := NewSlogLogger(&buf, slog.LevelWarn)

	log.Debug("mensaje debug")
	log.Info("mensaje info")
	log.Warn("calle sin arboles", "calle", "Calle Norte")
	log.Error("fallo de carga", "codigo", 500)

	lineas := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lineas) != 2 {
		t.Fatalf("se esperaban 2 lineas (WARN y ERROR), obtenidas %d:\n%s", len(lineas), buf.String())
	}

	var entradaWarn map[string]any
	if err := json.Unmarshal([]byte(lineas[0]), &entradaWarn); err != nil {
		t.Fatalf("la salida no es JSON valido: %v", err)
	}
	if entradaWarn["level"] != "WARN" || entradaWarn["msg"] != "calle sin arboles" || entradaWarn["calle"] != "Calle Norte" {
		t.Errorf("entrada WARN inesperada: %v", entradaWarn)
	}

	var entradaError map[string]any
	if err := json.Unmarshal([]byte(lineas[1]), &entradaError); err != nil {
		t.Fatalf("la salida no es JSON valido: %v", err)
	}
	if entradaError["level"] != "ERROR" || entradaError["msg"] != "fallo de carga" || entradaError["codigo"] != float64(500) {
		t.Errorf("entrada ERROR inesperada: %v", entradaError)
	}
}

func TestNewFileLoggerCreacionYAppend(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "subcarpeta", "app.log")

	// Primera apertura: crea subcarpeta y fichero
	log1, f1, err := NewFileLogger(ruta, "info")
	if err != nil {
		t.Fatalf("error creando file logger: %v", err)
	}
	log1.Info("primera entrada")
	if err := f1.Close(); err != nil {
		t.Fatalf("error cerrando primer fichero: %v", err)
	}

	// Segunda apertura: debe añadir sin borrar lo anterior (modo append)
	log2, f2, err := NewFileLogger(ruta, "debug")
	if err != nil {
		t.Fatalf("error reabriendo file logger: %v", err)
	}
	log2.Debug("segunda entrada")
	if err := f2.Close(); err != nil {
		t.Fatalf("error cerrando segundo fichero: %v", err)
	}

	contenido, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("no se pudo leer el fichero de log: %v", err)
	}
	texto := string(contenido)
	if !strings.Contains(texto, "primera entrada") || !strings.Contains(texto, "segunda entrada") {
		t.Errorf("el fichero no conserva ambas entradas:\n%s", texto)
	}
}

func TestNewFileLoggerErrores(t *testing.T) {
	dir := t.TempDir()

	casos := []struct {
		nombre string
		ruta   string
		nivel  string
	}{
		{"ruta vacia", "", "info"},
		{"ruta solo espacios", "   ", "info"},
		{"nivel invalido", filepath.Join(dir, "app.log"), "noexiste"},
		{"ruta apunta a un directorio", dir, "info"},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			log, f, err := NewFileLogger(tc.ruta, tc.nivel)
			if f != nil {
				_ = f.Close()
			}
			if err == nil || log != nil {
				t.Errorf("se esperaba error para ruta=%q nivel=%q, obtenido log=%v err=%v", tc.ruta, tc.nivel, log, err)
			}
		})
	}
}

func TestNoOpLogger(t *testing.T) {
	var log Logger = NoOpLogger{}
	log.Debug("debug", "k", "v")
	log.Info("info", "k", "v")
	log.Warn("warn", "k", "v")
	log.Error("error", "k", "v")
}