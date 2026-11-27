package main

import (
	"fmt"
	"os"

	"github.com/rs/zerolog"
	yaml "gopkg.in/yaml.v3"
)

var (
	MONGO_HOST                = getEnvVar("MONGO_HOST", "mongodb:27017")
	MONGO_DB_NAME             = getEnvVar("MONGO_DB_NAME", "graphoscope")
	MONGO_USER                = getEnvVar("MONGO_USER", "graphoscope")
	MONGO_PASSWORD            = getEnvVar("MONGO_PASSWORD", "password")
	GRAPHOSCOPE_ROOT_USER     = getEnvVar("GRAPHOSCOPE_ROOT_USER", "root")
	GRAPHOSCOPE_ROOT_PASSWORD = getEnvVar("GRAPHOSCOPE_ROOT_PASSWORD", "password")
	AUTHENTICATION_KEY        = getEnvVar("AUTHENTICATION_KEY", "new-authentication-key1234567890new-authentication-key1234567890")
	ENCRYPTION_KEY            = getEnvVar("ENCRYPTION_KEY", "new-encryption-keynew-encryption")
)

/*
 * Structure to store all the service settings.
 * Check "graphoscope.yaml.example" file for a detailed all fields description
 */
type Config struct {
	Server *struct {
		Host              string `yaml:"host"`
		Port              string `yaml:"port"`
		CertFile          string `yaml:"certFile"`
		KeyFile           string `yaml:"keyFile"`
		ReadTimeout       int    `yaml:"readTimeout"`
		ReadHeaderTimeout int    `yaml:"readHeaderTimeout"`
	} `yaml:"server"`

	Environment       string `yaml:"environment"`
	Plugins           string `yaml:"plugins"`
	Limit             int    `yaml:"limit"`
	StabilizationTime int    `yaml:"stabilizationTime"`

	Log *struct {
		File       string        `yaml:"file"`
		MaxSize    int           `yaml:"maxSize"`
		MaxBackups int           `yaml:"maxBackups"`
		MaxAge     int           `yaml:"maxAge"`
		Level      zerolog.Level `yaml:"level"`
	} `yaml:"log"`

	Upload *struct {
		Path             string `yaml:"path"`
		MaxSize          int64  `yaml:"maxSize"`
		MaxIndicators    int    `yaml:"maxIndicators"`
		DeleteInterval   int    `yaml:"deleteInterval"`
		DeleteExpiration int    `yaml:"deleteExpiration"`
	} `yaml:"upload"`

	Groups   string `yaml:"groups"`
	Features string `yaml:"features"`
	Docs     string `yaml:"docs"`

	Database struct {
		Users       string `yaml:"users"`
		Dashboards  string `yaml:"dashboards"`
		Notes       string `yaml:"notes"`
		Sessions    string `yaml:"sessions"`
		Definitions string `yaml:"definitions"`
		Formats     string `yaml:"formats"`
		Groups      string `yaml:"groups"`
		Cache       string `yaml:"cache"`
		Settings    string `yaml:"settings"`
		Timeout     int    `yaml:"timeout"`
		CacheTTL    int32  `yaml:"cacheTTL"`
	} `yaml:"database"`

	Sessions *struct {
		TTL        int    `yaml:"ttl"`
		CookieName string `yaml:"cookieName"`
	} `yaml:"sessions"`
}

/*
 * Load configuration from a YAML file.
 *
 * Service searches for the "./graphoscope.yaml" file by default.
 * however, "CONFIG" environment variable can be set to use a different file
 */
func loadConfig() error {
	path := "graphoscope.yaml"

	if os.Getenv("CONFIG") != "" {
		path = os.Getenv("CONFIG")
	}

	buffer, err := loadFileIntoString(path)
	if err != nil {
		return fmt.Errorf("Failed to open configuration file '%s': %s", path, err.Error())
	}

	err = yaml.Unmarshal([]byte(buffer), &config)
	if err != nil {
		return fmt.Errorf("Invalid configuration YAML file '%s': %s", path, err.Error())
	}

	return nil
}

/*
 * Load environment variable
 */
func getEnvVar(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	return fallback
}
