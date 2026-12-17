package main

import (
	"net/http"
	"strings" // <-- Add this import

	"github.com/gin-gonic/gin"
	"golang.org/x/net/html"
)

func main() {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "payment service online",
		})
	})

	r.POST("/process-receipt", func(c *gin.Context) {
		rawHtml := c.PostForm("html")
		_, err := html.Parse(strings.NewReader(rawHtml))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid html"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"processed": true})
	})

	r.Run(":8080")
}