package webscrapper

import (
	"log"
	"strings"

	"github.com/gocolly/colly"
)

func ScrapeData(url string) (string, error) {
	var price string

	c := colly.NewCollector(
		colly.AllowedDomains("www.temu.com"),
	)

	c.OnRequest(func(r *colly.Request) {
		log.Println("Visiting:", r.URL)
	})

	c.OnError(func(_ *colly.Response, err error) {
		log.Println("Scraper failed:", err)
	})

	c.OnHTML("#goods_price", func(e *colly.HTMLElement) {
		if price != "" {
			return
		}

		e.ForEach("span", func(_ int, el *colly.HTMLElement) {
			if price != "" {
				return
			}

			text := strings.TrimSpace(el.Text)
			if text != "" && strings.Contains(text, "€") {
				price = text
			}
		})
	})

	err := c.Visit(url)
	if err != nil {
		return "", err
	}

	c.Wait()
	return price, nil
}
