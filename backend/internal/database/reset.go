package database

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/THOTH0101/to-do_list_web_app/backend/internal/database/dbgen"
)

func Reset(ctx context.Context, database *sql.DB) error {
	if err := Migrate(ctx, database); err != nil {
		return err
	}
	transaction, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed transaction: %w", err)
	}
	defer transaction.Rollback()

	queries := dbgen.New(transaction)
	if err := clearSeedTables(ctx, queries); err != nil {
		return err
	}
	return nil
}

func clearSeedTables(ctx context.Context, queries *dbgen.Queries) error {
	deleteOperations := []func(context.Context) error{
		queries.DeleteUsers,
		queries.DeleteSessions,
		queries.DeleteTodoLists,
		queries.DeleteTodoItems,
	}
	for _, deleteRows := range deleteOperations {
		if err := deleteRows(ctx); err != nil {
			return fmt.Errorf("clear seed tables: %w", err)
		}
	}
	return nil
}
