package main

import (
	"book-management/config"
	"book-management/model"
	"book-management/route"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/gin-gonic/gin"
)

func main() {
	err:=godotenv.Load(".env")
	if err != nil {
		panic(err)
	}
	config.ConnectDB()
	model.Init()

	server := gin.Default()
	route.RegisterRoute(server)
	err = server.Run(":8080")

	if err != nil {
		panic(err)
	}
	fmt.Println("Listening at port 8080")
}
