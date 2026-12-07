package main

import (
	"embed"
	"log"
	"os"

	"notes/internal/services"
	"notes/internal/storage"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var frontendAssets embed.FS

func main() {
	if isMCPMode(os.Args[1:]) {
		if err := runMCPMode(); err != nil {
			log.Fatalf("run MCP server: %v", err)
		}
		return
	}

	db, dbPath, err := openApplicationDatabase()
	if err != nil {
		log.Fatalf("initialize database: %v", err)
	}

	repo := storage.NewRepository(db)
	if err := repo.SeedDefaults(); err != nil {
		log.Fatalf("seed defaults: %v", err)
	}

	container := services.NewContainer(repo, dbPath, false)

	if err := wails.Run(&options.App{
		Title:     "织录 Notes",
		Width:     1460,
		Height:    992,
		MinWidth:  1180,
		MinHeight: 760,
		AssetServer: &assetserver.Options{
			Assets: frontendAssets,
		},
		Bind: []any{
			container.App,
			container.Notebooks,
			container.Checklists,
			container.Notes,
			container.Tags,
			container.Search,
			container.Insights,
			container.Debug,
			container.MCP,
		},
	}); err != nil {
		log.Fatalf("run app: %v", err)
	}
}
