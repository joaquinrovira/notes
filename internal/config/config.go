package config

import (
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func New() (Config, error) {
	var cfg Config
	dotenv, err := godotenv.Read()
	if err == nil {
		cfg.dotenv = dotenv
	} else {
		cfg.dotenv = map[string]string{}
	}

	cfg.Production = strings.ToLower(OrZero(cfg, "ENV")) == "production"
	return cfg, nil
}

type Config struct {
	dotenv     map[string]string
	Production bool
}

func (cfg Config) String(key string) (v string, ok bool) {
	if v, ok := os.LookupEnv(key); ok {
		return v, true
	}
	if v, ok := cfg.dotenv[key]; ok {
		return v, true
	}
	return "", false
}
