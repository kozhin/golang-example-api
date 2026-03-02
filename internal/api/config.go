package api

import (
	"log/slog"
	"os"
	"strings"
)

const (
	appEnvVarName          = "API_ENV"
	appEnvVarValue         = "local"
	appPortVarName         = "API_PORT"
	appPortVarValue        = "8080"
	appLogLevelVarName     = "LOG_LEVEL"
	appLogLevelVarValue    = "error"
	appCAPathVarName       = "API_CA_PATH"
	appCAPathVarValue      = "ca.crt"
	appCertPathVarName     = "API_CERT_PATH"
	appCertPathVarValue    = "cert.crt"
	appCertKeyPathVarName  = "API_CERT_KEY_PATH"
	appCertKeyPathVarValue = "cert.key"

	appSecretVarName  = "API_SECRET"
	appSecretVarValue = ""
)

// Config ...
type Config struct {
	Env      string
	Port     string
	LogLevel string
	CA       string
	Cert     string
	CertKey  string
	Secret   string
}

// NewConfig() function ...
func NewConfig() *Config {
	var (
		env      string
		port     string
		logLevel string
		ca       string
		cert     string
		certKey  string
		secret   string
	)

	if env = os.Getenv(appEnvVarName); env == "" {
		env = appEnvVarValue
	}

	if port = os.Getenv(appPortVarName); port == "" {
		port = appPortVarValue
	}

	if logLevel = os.Getenv(appLogLevelVarName); logLevel == "" {
		logLevel = appLogLevelVarValue
	}

	if ca = os.Getenv(appCAPathVarName); ca == "" {
		ca = appCAPathVarValue
	}

	if cert = os.Getenv(appCertPathVarName); cert == "" {
		cert = appCertPathVarValue
	}

	if certKey = os.Getenv(appCertKeyPathVarName); certKey == "" {
		certKey = appCertKeyPathVarValue
	}

	if secret = os.Getenv(appSecretVarName); secret == "" {
		secret = appSecretVarValue
	}

	return &Config{
		Env:      env,
		Port:     port,
		LogLevel: logLevel,
		CA:       ca,
		Cert:     cert,
		CertKey:  certKey,
		Secret:   secret,
	}
}

// SetLogLevel() function ...
func (c *Config) SetLogLevel() slog.Level {
	switch strings.ToLower(c.LogLevel) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
