package main

import (
	"github.com/gin-gonic/gin"
)

func h1(c *gin.Context) {
	c.String(200, "ruabeetu cute")
}

func main() {
	// ctx := context.Background()

	router := gin.Default()

	router.GET("/ruabeetu", h1)
	router.Run(":8000")
}
