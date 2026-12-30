package config

import (
	"errors"
	"os"
	"strings"
	"time"

	"NoSunToday/internal/logger"

	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/etcd/v2"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	LogFile   string `koanf:"log_file"`
	LogLevel  string `koanf:"log_level"`
	DatosPath string `koanf:"datos_path"`
}

var defaults = map[string]any{
	"log_file":   "logs/nosuntoday.log",
	"log_level":  "info",
	"datos_path": "data/atarfe.json",
}

func Load(log logger.Logger) (Config, error) {
	var remote koanf.Provider
	if endpoints := os.Getenv("ETCD_ENDPOINTS"); endpoints != "" {
		key := os.Getenv("ETCD_KEY")
		if key == "" {
			key = "nosuntoday/config"
		}
		p, err := etcd.Provider(etcd.Config{
			Endpoints:   strings.Split(endpoints, ","),
			DialTimeout: 2 * time.Second,
			Key:         key,
		})
		if err != nil {
			log.Warn("no se pudo conectar a etcd, usando configuración local", "error", err)
		} else {
			remote = p
		}
	}
	return load(remote, json.Parser(), log)
}

func load(remote koanf.Provider, parser koanf.Parser, log logger.Logger) (Config, error) {
	k := koanf.New(".")

	if err := k.Load(confmap.Provider(defaults, "."), nil); err != nil {
		return Config{}, err
	}

	if remote != nil {
		if err := k.Load(remote, parser); err != nil {
			log.Warn("error leyendo configuración remota, usando fallback", "error", err)
		}
	}

	if err := k.Load(env.Provider(".", env.Opt{
		Prefix: "NOSUNTODAY_",
		TransformFunc: func(k, v string) (string, any) {
			return strings.ToLower(strings.TrimPrefix(k, "NOSUNTODAY_")), v
		},
	}), nil); err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return Config{}, err
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if _, err := logger.ParseLevel(c.LogLevel); err != nil {
		return err
	}
	if strings.TrimSpace(c.LogFile) == "" {
		return errors.New("log_file no puede estar vacío")
	}
	if strings.TrimSpace(c.DatosPath) == "" {
		return errors.New("datos_path no puede estar vacío")
	}
	return nil
}