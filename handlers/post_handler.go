package handlers

import (
	"net/http"
	"strconv"

	"github.com/luisMartinezM98/gopost-api/server"
)

type Post struct {
	Id      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"Content"`
}

var posts []Post
var nextId = 1

func GetPosts(c *server.Context) {
	err := c.JSON(http.StatusOK, posts)
	if err != nil {
		http.Error(c.RWrite, "error al codigicar JSON", http.StatusInternalServerError)
	}
}

func CreatePost(c *server.Context) {
	var post Post

	err := c.BindJSON(post)
	if err != nil {
		http.Error(c.RWrite, "Error al decodificar JSON", http.StatusBadRequest)
	}

	post.Id = nextId
	nextId++
	posts = append(posts, post)

	err = c.JSON(http.StatusCreated, post)
	if err != nil {
		http.Error(c.RWrite, "Error al codificar JSON", http.StatusInternalServerError)
	}
}

func GetPostByID(c *server.Context) {
	idStr := c.Request.PathValue("id")
	id, _ := strconv.Atoi(idStr)

	for _, post := range posts {
		if post.Id == id {
			c.JSON(http.StatusOK, post)
			return
		}
	}
	http.Error(c.RWrite, "Post no encontrado", http.StatusNotFound)
}
