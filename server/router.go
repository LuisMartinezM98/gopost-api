package server

import "net/http"

func (app *App) GET(path string, handler func(*Context)) {
	app.mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		handler(&Context{
			RWrite:  w,
			Request: r,
			Cxt:     r.Context(),
		})
	})
	app.handlerCount++
}

func (app *App) POST(path string, handler func(*Context)) {
	app.mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		handler(&Context{
			RWrite:  w,
			Request: r,
			Cxt:     r.Context(),
		})
	})
	app.handlerCount++
}

//Put

func (app *App) PUT(path string, handler func(*Context)) {
	app.mux.HandleFunc("PUT "+path, func(w http.ResponseWriter, r *http.Request) {
		handler(&Context{
			RWrite:  w,
			Request: r,
			Cxt:     r.Context(),
		})
	})
	app.handlerCount++
}
func (app *App) DELETE(path string, handler func(*Context)) {
	app.mux.HandleFunc("DELETE "+path, func(w http.ResponseWriter, r *http.Request) {
		handler(&Context{
			RWrite:  w,
			Request: r,
			Cxt:     r.Context(),
		})
	})
	app.handlerCount++
}
