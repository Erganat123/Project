package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"bookstore/models"

	"github.com/gorilla/mux"
)

var Books []models.Book
var bookID = 1

func GetBooks(w http.ResponseWriter, r *http.Request) {

	category := r.URL.Query().Get("category")
	pageStr := r.URL.Query().Get("page")

	page := 1
	if pageStr != "" {
		p, _ := strconv.Atoi(pageStr)
		if p > 0 {
			page = p
		}
	}

	pageSize := 5
	start := (page - 1) * pageSize
	end := start + pageSize

	filtered := []models.Book{}

	for _, book := range Books {

		if category != "" {
			cid, _ := strconv.Atoi(category)
			if book.CategoryID != cid {
				continue
			}
		}

		filtered = append(filtered, book)
	}

	if start > len(filtered) {
		start = len(filtered)
	}

	if end > len(filtered) {
		end = len(filtered)
	}

	json.NewEncoder(w).Encode(filtered[start:end])
}

func CreateBook(w http.ResponseWriter, r *http.Request) {

	var book models.Book

	json.NewDecoder(r.Body).Decode(&book)

	if book.Title == "" || book.Price <= 0 {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	book.ID = bookID
	bookID++

	Books = append(Books, book)

	json.NewEncoder(w).Encode(book)
}

func GetBook(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for _, book := range Books {
		if book.ID == id {
			json.NewEncoder(w).Encode(book)
			return
		}
	}

	http.NotFound(w, r)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for i, book := range Books {

		if book.ID == id {

			json.NewDecoder(r.Body).Decode(&Books[i])

			Books[i].ID = id

			json.NewEncoder(w).Encode(Books[i])
			return
		}
	}

	http.NotFound(w, r)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])

	for i, book := range Books {

		if book.ID == id {

			Books = append(Books[:i], Books[i+1:]...)

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.NotFound(w, r)
}
