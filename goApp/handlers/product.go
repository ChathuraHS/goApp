package handlers

import (
	"goApp/handlers/data"
	"log"
	"net/http"
)

type Products struct {
	l *log.Logger // log.logger is a pointer to a log.Logger instance which is used to log messages by the Products handler
}

func NewProducts(l *log.Logger) *Products {
	return &Products{l} // NewProducts is a constructor function that creates a new Products handler with the provided logger
}

func (p *Products) ServeHTTP(rw http.ResponseWriter, r *http.Request) { //
	if r.Method == http.MethodGet {
		p.getProducts(rw, r) // If the request method is GET, call the getProducts method to handle the request
		return
	}
	// catch all for unsupported methods
	rw.WriteHeader(http.StatusMethodNotAllowed) // If the request method is not GET, return a 405 Method Not Allowed status code
}

func (p *Products) getProducts(rw http.ResponseWriter, h *http.Request) {
	lp := data.GetProducts() // GetProducts returns a slice of pointers to Product structs that contains the list of products
	err := lp.ToJSON(rw)     // ToJson encodes the Products slice into JSON and writes it to the provided io.Writer
	if err != nil {
		http.Error(rw, "Unable to marshal product list", http.StatusInternalServerError) // If there is an error during marshaling, return a 500 Internal Server Error
	}
}
