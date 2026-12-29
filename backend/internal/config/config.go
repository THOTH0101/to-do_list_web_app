// Package config is application configuration file
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultDatabaseFilename = "todo.sqlite"
	defaultPort             = "3030"
)

type Config struct {
	Port         int
	DatabasePath string
}

func Load(workingDirectory string) (Config, error) {
	if err := godotenv.Load(filepath.Join(workingDirectory, ".env")); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}
	return parse(processEnvironment(), workingDirectory)
}

func parse(environment map[string]string, workingDirectory string) (Config, error) {
	port, err := strconv.Atoi(valueOrDefault(environment, "PORT", defaultPort))
	if err != nil {
		return Config{}, err
	}
	databasePath := environment["DATABASE_URL"]
	if databasePath == "" {
		databasePath = filepath.Join(workingDirectory, "data", defaultDatabaseFilename)
	}
	return Config{Port: port, DatabasePath: databasePath}, nil
}

func processEnvironment() map[string]string {
	environment := make(map[string]string)
	for _, entry := range os.Environ() {
		name, value, found := strings.Cut(entry, "=")
		if found {
			environment[name] = value
		}
	}
	return environment
}

func valueOrDefault(environment map[string]string, name, fallback string) string {
	if value := environment[name]; value != "" {
		return value
	}
	return fallback
}
