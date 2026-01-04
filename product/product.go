package product

import (
	"web-scraping/db"
	"web-scraping/webscrapper"
)

type Product struct {
	Url     string
	Product string
	Price   string
}

func (p *Product) Save(url, product, price string) error {

	p.Product = product
	p.Price = price

	query := `
	INSERT INTO data(url, field, response)
	VALUES (?,?,?)
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(p.Url, p.Product, p.Price)

	return err
}

func (p *Product) GetData(url string) error {
	p.Url = url

	price, err := webscrapper.ScrapeData(url)

	return nil

}
