package main

import (
	"log"
	"net/http"

	"bookstore/handlers"

	"github.com/gorilla/mux"
)

func main() {

	r := mux.NewRouter()

	// BOOK ROUTES
	r.HandleFunc("/books", handlers.GetBooks).Methods("GET")
	r.HandleFunc("/books", handlers.CreateBook).Methods("POST")
	r.HandleFunc("/books/{id}", handlers.GetBook).Methods("GET")
	r.HandleFunc("/books/{id}", handlers.UpdateBook).Methods("PUT")
	r.HandleFunc("/books/{id}", handlers.DeleteBook).Methods("DELETE")

	// AUTHOR ROUTES
	r.HandleFunc("/authors", handlers.GetAuthors).Methods("GET")
	r.HandleFunc("/authors", handlers.CreateAuthor).Methods("POST")

	// CATEGORY ROUTES
	r.HandleFunc("/categories", handlers.GetCategories).Methods("GET")
	r.HandleFunc("/categories", handlers.CreateCategory).Methods("POST")

	log.Println("Server running on port 8080")

	log.Fatal(http.ListenAndServe(":8080", r))
}
