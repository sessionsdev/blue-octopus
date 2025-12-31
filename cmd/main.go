package main

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	"github.com/sessionsdev/blue-octopus/internal/router"
)

func main() {
	staticPath := filepath.Join(".", "static")
	router.Init(staticPath)

	fmt.Println("Server is running at http://localhost:8090")
	log.Fatal(http.ListenAndServe(":8090", nil))
}
