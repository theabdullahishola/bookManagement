package model

import (
	"book-management/config"
	"errors"
	"log"

	"gorm.io/gorm"
)

type Book struct {
	gorm.Model
	Name        string `json:"name"`
	Author      string `json:"author"`
	Publication string `json:"publication"`
	UserID      string `json:"userID" gorm:"size:8"`
	User        User   `gorm:"foreignKey:UserID;references:UID" json:"-" binding:"-"`
}

func Init() {

	err := config.DB.AutoMigrate(&User{}, &Book{})

	if err != nil {
		log.Fatal(err)
	}

}

func (b *Book) CreateBook() {
	config.DB.Create(&b)
}

func GetAllBooks() []Book {
	var books []Book
	config.DB.Find(&books)
	return books
}
func GetBookbyID(id int64) (Book, error) {
	var book Book
	result := config.DB.Where("id = ?", id).Find(&book)

	if result.Error != nil {
		return Book{}, result.Error
	}
	if result.RowsAffected == 0 {
		return Book{}, errors.New("book not found")
	}
	return book, nil
}

func (b *Book) Update() error {

	db := config.DB.Model(&Book{}).Where("id = ?", b.ID).Updates(&Book{
		Name:        b.Name,
		Author:      b.Author,
		Publication: b.Publication,
	})

	if db.Error != nil {
		return errors.New("failed to Update")
	}

	return nil
}
func (b *Book) Delete() error {
	db := config.DB.Where("id =?", b.ID).Delete(&Book{})
	if db.Error != nil {
		return errors.New("failed to delete")
	}
	return nil
}
