package route

import (
	"book-management/model"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getBook(c *gin.Context) {

	books := model.GetAllBooks()

	c.JSON(http.StatusOK, books)
}
func createBook(c *gin.Context) {

	userId := c.GetString("uid")
	var books model.Book

	err := c.ShouldBindJSON(&books)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant parse data"})
		return
	}
	books.UserID = userId
	books.CreateBook()
	c.JSON(http.StatusAccepted, gin.H{"message": "successful"})
}
func getBookbyID(c *gin.Context) {

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	book, err := model.GetBookbyID(id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "cant fetch book"})
		return
	}
	c.JSON(http.StatusOK, book)

}

func updateBook(c *gin.Context) {

	userId := c.GetString("uid")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	book, err := model.GetBookbyID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant get the appropriate book with id"})
		return
	}

	if book.UserID != userId {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized to update"})
		return
	}

	var books model.Book

	err = c.ShouldBindJSON(&books)
	books.ID = uint(id)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant parse data"})
		return
	}

	err = books.Update()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "cant update book"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "successful"})
}

func deleteBook(c *gin.Context) {
	userId := c.GetString("uid")
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}

	book, err := model.GetBookbyID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant get the appropriate book with id"})
		return
	}

	if book.UserID != userId {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized to delete"})
		return
	}

	err = book.Delete()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "cant delete book"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "successful"})
}
