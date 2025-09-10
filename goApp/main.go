package main

import (
	"context"
	"goApp/handlers"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {

	l := log.New(os.Stdout, "product-api ", log.LstdFlags)

	//create the handlers
	ph := handlers.NewProducts(l)

	//create a new ServeMux and register the handlers
	sm := http.NewServeMux()
	sm.Handle("/", ph)

	s := &http.Server{
		Addr:         ":8080",
		Handler:      sm,
		IdleTimeout:  120 * time.Second, // IdleTimeout is the maximum duration for which the server will wait for the next request before closing the connection
		ReadTimeout:  1 * time.Second,   // ReadTimeout is the maximum duration for reading the entire request, including the body
		WriteTimeout: 1 * time.Second,   // WriteTimeout is the maximum duration for writing the response
	}

	go func() {

		l.Println("Starting server on port 8080")

		err := s.ListenAndServe()
		if err != nil {
			l.Printf("Error starting server: %s", err)
			os.Exit(1)
		}
	}()

	c := make(chan os.Signal)      // c is a channel that will receive OS signals, make(chan os.Signal) creates a new channel of type os.Signal
	signal.Notify(c, os.Interrupt) // Notify the channel when an interrupt signal is received (Ctrl+C)
	signal.Notify(c, os.Kill)      // Notify the channel when a kill signal is received

	sig := <-c // Wait for a signal to be received on the channel
	l.Println("Received terminate, graceful shutdown", sig)

	// http.ListenAndServe(":8080", hh) this would work too, but adding the handler to a ServeMux allows for more handlers to be added later
	// if you pass nil as the second argument to ListenAndServe, it will use the default ServeMux
	// http.ListenAndServe(":8080", nil) this would also work, as the	 default ServeMux is used if nil is passed

	tc, _ := context.WithTimeout(context.Background(), 30*time.Second)
	s.Shutdown(tc) // Shutdown gracefully shuts down the server without interrupting any active connections
}
