package main

import (
	// "fmt"
	"log"
	"net/http"
)

func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Устанавливаем заголовки CORS
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        // Обрабатываем preflight запросы
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}


func welcomeHandler(w http.ResponseWriter, r *http.Request) {
	// w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	// fmt.Fprint(w, "ПРивет")

	w.Write([]byte(`{"message": "Hello"}`))
}

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/welcome", welcomeHandler)

	handler := corsMiddleware(mux)

	log.Print("Server running")

	http.ListenAndServe(":7600", handler)
}