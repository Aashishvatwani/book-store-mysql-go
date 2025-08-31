package models

import (
	"github.com/Aashishvatwani/book-store-mysql-go/pkg/config"
	"github.com/jinzhu/gorm"
)

var db *gorm.DB

type Book struct {
	gorm.Model
	Name        string `gorm:"column:name"`
	Author      string `gorm:"column:author"`
	Publication string `gorm:"column:publication"`
}

func init() {
	config.Connect()
	db = config.GetDb()
	db.AutoMigrate(&Book{})
}
func (b *Book) CreateBook() *Book {
	db.NewRecord(b)
	db.Create(&b)
	return b
}
func GetAllBooks() []Book {
	var books []Book
	db.Find(&books)
	return books
}
func GetBookByID(id uint) (*Book, *gorm.DB) {
	var book Book
	db := db.Where("id=?", id).Find(&book)
	return &book, db
}
func DeleteBook(id int64) Book {
	var book Book
	db.Where("id=?", id).Delete(&book)
	return book
}
