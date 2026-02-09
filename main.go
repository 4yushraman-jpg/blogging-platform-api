package main

import (
	"blogging-platform/database"
	"blogging-platform/handlers"
	"blogging-platform/middleware"
	"fmt"
	"net/http"
)

func main() {
	database.InitDB()

	http.HandleFunc("/api/signup", handlers.SignupHandler)
	http.HandleFunc("/api/login", handlers.LoginHandler)

	http.HandleFunc("/api/posts", handlers.GetPostsHandler)

	http.HandleFunc("/api/create", middleware.AuthMiddleware(handlers.CreatePostHandler))
	http.HandleFunc("/api/update/{id}", middleware.AuthMiddleware(handlers.UpdatePostHandler))
	http.HandleFunc("/api/delete/{id}", middleware.AuthMiddleware(handlers.DeletePostHandler))

	fmt.Println("Server starting on port 8080...")
	http.ListenAndServe(":8080", nil)
}
