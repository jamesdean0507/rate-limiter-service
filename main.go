package main

import (
	"fmt"
	"net/http"
	"os"

	"example.com/handlers"
	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// This method initializes the web-server and
// exposes rest api's related to the rate limiter.
func main() {
	// Initialize logger. Set format to json
	logrus.SetFormatter(&logrus.JSONFormatter{})

	// Fetch port from env. If missing, set to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Define rest api routes
	r := mux.NewRouter()
	r.HandleFunc("/user", handlers.InitializeUser).Methods("POST")
	r.HandleFunc("/user/{user_id}", handlers.RateLimit).Methods("GET")

	// Start the web server
	logrus.Infof("Starting server at http://localhost:%s", port)
	err := http.ListenAndServe(":"+port, r)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
