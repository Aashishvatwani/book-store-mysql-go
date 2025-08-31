package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Aashishvatwani/book-store-mysql-go/pkg/models"
	"github.com/Aashishvatwani/book-store-mysql-go/pkg/utils"
	"github.com/gorilla/mux"
)

var NewBook models.Book

func GetBook(w http.ResponseWriter, r *http.Request) {
	newBooks := models.GetAllBooks()
	res, _ := json.Marshal(newBooks)
	w.Header().Set("Content-type", "pkglication/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
func GetBookByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bookid := vars["id"]
	ID, err := strconv.ParseInt(bookid, 0, 0)
	if err != nil {
		fmt.Println("error while parsing")
	}
	newBooks, _ := models.GetBookByID(uint(ID))
	res, _ := json.Marshal(newBooks)
	w.Header().Set("Content-type", "pkglication/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
func CreateBook(w http.ResponseWriter, r *http.Request) {
	CreateBook := &models.Book{}

	utils.ParseBody(r, CreateBook)
	b := CreateBook.CreateBook()
	res, _ := json.Marshal(b)

	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bookid := vars["id"]
	ID, error := strconv.ParseInt(bookid, 0, 0)
	if error != nil {
		fmt.Println("error while parsing")
	}
	book := models.DeleteBook(ID)
	res, _ := json.Marshal(book)
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	var updateBook = &models.Book{}

	utils.ParseBody(r, updateBook)
	vars := mux.Vars(r)
	fmt.Println(vars)
	bookid := vars["id"]
	ID, error := strconv.ParseInt(bookid, 0, 0)
	if error != nil {
		fmt.Println("error while parsing ", error)
	}
	booksDetail, db := models.GetBookByID(uint(ID))
	if updateBook.Name != "" {
		booksDetail.Name = updateBook.Name
	}
	if updateBook.Author != "" {
		booksDetail.Author = updateBook.Author
	}
	if updateBook.Publication != "" {
		booksDetail.Publication = updateBook.Publication
	}
	db.Save(&booksDetail)

	res, _ := json.Marshal(booksDetail)
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
