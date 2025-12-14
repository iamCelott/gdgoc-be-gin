package main

import (
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	
	if err != nil {
		panic(".env file not found")
	}

	r := gin.Default()

	r.Run()
}
