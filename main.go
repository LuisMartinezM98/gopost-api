package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/luisMartinezM98/gopost-api/config"
	"github.com/luisMartinezM98/gopost-api/handlers"
	"github.com/luisMartinezM98/gopost-api/server"
)

func hola(w http.ResponseWriter, r *http.Request) {

	name := r.URL.Query().Get("name")
	age := r.URL.Query().Get("age")

	datos := map[string]string{
		"name":    name,
		"age":     age,
		"mensaje": "¡Hola desde Go!",
		"status":  "Ok",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(datos)
	if err != nil {
		http.Error(w, "Error al codificar JSON", http.StatusInternalServerError)
	}
}

func health(c *server.Context) {
	c.Send("Servidor corriendo")
}

func main() {

	// mux := http.NewServeMux()

	// mux.HandleFunc("GET /hola/info", hola)
	// mux.HandleFunc("GET /health", health)

	// mux.HandleFunc("GET /posts", handlers.GetPosts)
	// mux.HandleFunc("POST /posts", handlers.CreatePost)
	// mux.HandleFunc("GET /post/{id}", handlers.GetPostByID)

	// fmt.Println("Servidor iniciando en http://localhost:8080")
	// http.ListenAndServe(":8080", mux)

	config := config.LoadConfig()
	app := server.NewApp()

	app.GET("/health", health)
	// mux.HandleFunc("GET /posts", handlers.GetPosts)
	app.GET("/posts", handlers.GetPosts)
	// mux.HandleFunc("POST /posts", handlers.CreatePost)
	app.POST("/posts", handlers.CreatePost)
	// mux.HandleFunc("GET /post/{id}", handlers.GetPostByID)
	app.GET("/posts/{id}", handlers.GetPostByID)

	err := app.RunServer(config.Port, config.URLServer)

	if err != nil {
		log.Fatal("Error al iniciar el servidor: ", err)
	}
}
