package routes

import (
	"net/http"
	"web-scraping/product"

	"github.com/gin-gonic/gin"
)

func getData(context *gin.Context) {

	var product product.Product
	url := context.Query("url")

	if url == "" {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Url or field can't be empty"})
		return
	}

	// value := scrapper.ScrapeData(url, field)
	err := product.Save(url, "", "")
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not scrape the website", "error": err})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Data Successfully scraped", "url": url})
}
