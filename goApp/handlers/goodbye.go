package handlers

import (
	"log"
	"net/http"
)

type Goodbye struct {
	l *log.Logger
}

func NewGoodbye(l *log.Logger) *Goodbye {
	return &Goodbye{l}
}

func (g *Goodbye) ServeHTTP(rw http.ResponseWriter, r *http.Request) { // ResponseWriter is an interface that allows you to write HTTP responses
	// Request is a struct that contains all the information about the HTTP request (therfor *)
	rw.Write([]byte("Goodbye, world!")) // Write writes the data to the ResponseWriter
}
