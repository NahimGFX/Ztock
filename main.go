package main

import (
	"embed"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"ztock/internal/app"
	"ztock/internal/repository"
	"ztock/internal/service"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	dataDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "Ztock", "ztock.db")
	db, err := repository.Open(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	api := app.New(service.New(db, dbPath))
	applicationInstance := application.New(application.Options{
		Name:        "Ztock",
		Description: "Planificador sencillo de inventario",
		Services:    []application.Service{application.NewService(api)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	})
	applicationInstance.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Ztock · Inventario", Width: 1440, Height: 900, MinWidth: 1050, MinHeight: 680, URL: "/",
	})
	if err := applicationInstance.Run(); err != nil {
		log.Fatal(err)
	}
}
