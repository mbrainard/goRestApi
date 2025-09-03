package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/mbrainard/goRestApi/internal/handlers"
	"github.com/mbrainard/goRestApi/internal/routes"
	"github.com/mbrainard/goRestApi/serverconfig"
)

func main() {
	fmt.Println("Go Rest API")
	//load server configuration
	config, err := serverconfig.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config %v", err)
	}

	//Declare handler
	handler := handlers.NewHandlers()

	// Setup server
	mux := http.NewServeMux()

	//Create Routes
	routes.SetupRoutes(mux, handler)

	//instantiate server
	serverAddr := fmt.Sprintf(":%s", config.ServerPort)
	server := &http.Server{
		Addr:    serverAddr,
		Handler: mux,
	}
	fmt.Printf("Server is up. Port: %s\n", serverAddr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server did not start: %v", err)
	}
}
