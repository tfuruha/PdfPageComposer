package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

// HDディスプレイ（1280x720）のタスクバー・タイトルバーを除いた作業領域にも収まる初期ウィンドウサイズ定義。
const (
	defaultWindowWidth  = 1120
	defaultWindowHeight = 620
	minWindowWidth      = 840
	minWindowHeight     = 560
)

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "PdfPageComposer",
		Width:     defaultWindowWidth,
		Height:    defaultWindowHeight,
		MinWidth:  minWindowWidth,
		MinHeight: minWindowHeight,
		AssetServer: &assetserver.Options{
			Assets:     assets,
			Middleware: app.localPDFMiddleware,
		},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: false,
			CSSDropProperty:    "--wails-drop-target",
			CSSDropValue:       "drop",
		},
		BackgroundColour: &options.RGBA{R: 248, G: 250, B: 252, A: 1},
		OnStartup:        app.startup,
		OnDomReady:       app.domReady,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatalf("Error starting application: %v", err)
	}
}
