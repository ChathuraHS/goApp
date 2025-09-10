package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

type Hello struct {
	l *log.Logger
}

func NewHello(l *log.Logger) *Hello {
	return &Hello{l}
}

func (h *Hello) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	h.l.Println("Hello, world!")
	d, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(rw, "Error reading request body", http.StatusBadRequest)
		// rw.WriteHeader(http.StatusBadRequest)
		// fmt.Fprintf(rw, "Error reading request body: %v", err)
		// rw.Write([]byte("Bad Request")) the http.Error function does this 3 lines for you
		return
	}

	fmt.Fprintf(rw, "You sent: %s", d)
}
