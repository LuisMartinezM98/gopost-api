package server

import (
	"fmt"
	"net/http"
	"strings"
)

type App struct {
	mux          *http.ServeMux
	handlerCount int
}

func NewApp() *App {
	return &App{
		mux:          http.NewServeMux(),
		handlerCount: 0,
	}
}

func (app *App) RunServer(port, urlServer string) error {
	app.printBanner(urlServer, port)
	server := &http.Server{
		Addr:    port,
		Handler: app.mux,
	}

	// log.Printf("Run server: %s%s\n", urlServer, port)
	return server.ListenAndServe()
}

func (app *App) printBanner(urlServer, port string) {
	url := fmt.Sprintf("%s%s", urlServer, port)
	handleCount := fmt.Sprintf("Handlers .....: %d", app.handlerCount)

	fmt.Println("--------------------------------------------------")
	fmt.Printf("|%s|\n", textCenter("My server v1.0.0", 51))
	fmt.Printf("|%s|\n", textCenter(url, 51))
	fmt.Printf("|%s|\n", textCenter(handleCount, 51))
	fmt.Println("--------------------------------------------------")
}

func textCenter(text string, width int) string {
	if len(text) >= width {
		return text[:width]
	}
	padding := (width - len(text)) / 2
	return strings.Repeat(" ", padding) + text + strings.Repeat(" ", width-len(text)-padding)
}
