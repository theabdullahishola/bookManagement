package route

import (
	"book-management/model"
	"book-management/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func login(c *gin.Context) {
	var user model.User

	err := c.ShouldBindJSON(&user)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant parse data"})
		return
	}
	
	err = user.Validate()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "login failed"})
		return
	}
	token, err:= utils.GetToken(user.Email, user.UID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "could not authenticate user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "sucessfully log in", "token": token})
}

func signUp(c *gin.Context) {
	var user model.User

	err := c.ShouldBindJSON(&user)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "cant parse data"})
		return
	}
	err = user.NewUser()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "signup failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "sucess", "ID": user.UID})
}
