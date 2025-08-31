package config

import (
	"fmt"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
)

var (
	DB *gorm.DB
)

func Connect() {
	d, err := gorm.Open("mysql", "root:bharatloveyash123#@tcp(127.0.0.1:3306)/bookstore?charset=utf8&parseTime=True&loc=Local")

	if err != nil {
		panic(err)
	} else {
		fmt.Println("Database connected successfully")
	}
	DB = d
}
func GetDb() *gorm.DB {
	return DB
}
