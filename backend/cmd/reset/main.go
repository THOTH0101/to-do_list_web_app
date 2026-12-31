package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/config"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	appConfig, err := config.Load(workingDirectory)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	databaseConnection, err := database.Open(ctx, appConfig.DatabasePath)
	if err != nil {
		return err
	}
	defer databaseConnection.Close()

	if err := database.Reset(ctx, databaseConnection); err != nil {
		return fmt.Errorf("reset database: %w", err)
	}
	fmt.Printf("Reset %s\n", appConfig.DatabasePath)
	return nil
}
