package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.StaticFile("/", "./public/index.html")
	r.Static("/css", "./public/css")
	r.Static("/components", "./public/components")
	r.GET("/ping", ping)
	r.GET("/gong", gong)

	r.Run()
}

func ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}
func gong(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "gung",
	})
}
