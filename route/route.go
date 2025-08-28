package route

import (
	"book-management/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoute(s *gin.Engine) {

	authenticate:= s.Group("/")

	authenticate.Use(middleware.Authenticate)

	authenticate.POST("/book",  createBook)
	authenticate.PUT("/book/:id", updateBook)
	authenticate.DELETE("/book/:id", deleteBook)

	s.GET("/book", getBook)
	s.GET("/book/:id", getBookbyID)
	s.POST("/login", login)
	s.POST("/signup", signUp)
}
