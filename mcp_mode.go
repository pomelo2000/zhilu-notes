package main

import (
	"context"
	"os"

	notemcp "notes/internal/mcp"
	"notes/internal/services"
	"notes/internal/storage"
)

func isMCPMode(args []string) bool {
	for _, arg := range args {
		if arg == "--mcp" {
			return true
		}
	}
	return false
}

func runMCPMode() error {
	db, dbPath, err := openApplicationDatabase()
	if err != nil {
		return err
	}

	repo := storage.NewRepository(db)
	if err := repo.SeedDefaults(); err != nil {
		return err
	}

	container := services.NewContainer(repo, dbPath, false)
	server := notemcp.NewServer(container)
	return server.ServeJSONRPC(context.Background(), os.Stdin, os.Stdout)
}
