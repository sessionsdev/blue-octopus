package router

import (
	"log"
	"net/http"

	"github.com/sessionsdev/blue-octopus/internal/profile"
)

func Init(staticPath string) {
	// Initialize the handlers
	initializeStaticRoutes(staticPath)
	initializeWebRoutes()
}

// intialize the public routes
func initializeWebRoutes() {
	http.Handle("/", RequestLoggerMiddleware(http.HandlerFunc(profile.ServeHome)))
	http.Handle("/pettijohn", RequestLoggerMiddleware(http.HandlerFunc(profile.ServePettijohnProfile)))
}

// intialize the static files
func initializeStaticRoutes(staticPath string) {
	// handle static files
	fs := http.FileServer(http.Dir(staticPath))
	http.Handle("/static/", RequestLoggerMiddleware(http.StripPrefix("/static/", fs)))
}

func RequestLoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL)
		next.ServeHTTP(w, r)
	})
}
