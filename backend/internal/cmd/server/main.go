package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/config"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database"
	"github.com/THOTH0101/to-do_list_web_app/backend/internal/httpserver"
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
	apiConfig, err := config.Load(workingDirectory)
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	databaseConnection, err := database.Open(ctx, apiConfig.DatabasePath)
	if err != nil {
		return err
	}
	defer databaseConnection.Close()
	if err := database.Migrate(ctx, databaseConnection); err != nil {
		return err
	}
	api, err := httpserver.New(databaseConnection)
	if err != nil {
		return err
	}
	apiServer := httpserver.NewServer(fmt.Sprintf(":%d", apiConfig.Port), api.Handler)
	log.Printf("To-Do Server is running at http://localhost:%d", apiConfig.Port)
	return apiServer.ListenAndServe()
}
