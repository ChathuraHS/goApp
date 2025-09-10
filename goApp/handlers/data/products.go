package data

import (
	"encoding/json"
	"io"
	"time"
)

// Product defines the structure for an API product
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float32 `json:"price"`
	SKU         string  `json:"sku"`
	CreatedOn   string  `json:"-"` // CreatedOn is not included in the JSON response
	UpdatedOn   string  `json:"-"` // UpdatedOn is not included in the JSON response
	DeletedOn   string  `json:"-"` // DeletedOn is not included in the JSON response
}

type Products []*Product // Products is a slice of pointers to Product structs

func (p *Products) ToJSON(w io.Writer) error { // ToJSON encodes the Products slice into JSON and writes it to the provided io.Writer
	e := json.NewEncoder(w)
	return e.Encode(p) // Encode encodes the Products slice into JSON and writes it to the provided io.Writer
}

func GetProducts() Products { // GetProducts returns a slice of pointers to Product structs
	return productList // productList is a slice of pointers to Product structs that contains the list of products
}

var productList = []*Product{
	&Product{
		ID:          1,
		Name:        "Latte",
		Description: "Frothy milky coffee",
		Price:       2.45,
		SKU:         "abc323",
		CreatedOn:   time.Now().UTC().String(),
		UpdatedOn:   time.Now().UTC().String(),
	},
	&Product{
		ID:          2,
		Name:        "Espresso",
		Description: "Short and strong coffee without milk",
		Price:       1.99,
		SKU:         "fjd34",
		CreatedOn:   time.Now().UTC().String(),
		UpdatedOn:   time.Now().UTC().String(),
	},
}
