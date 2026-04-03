package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/manishchandrapaneru/movie-crud/internal/handler"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/movies", handler.GetMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", handler.GetMovie).Methods("GET")
	r.HandleFunc("/movies", handler.CreateMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", handler.UpdateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", handler.DeleteMovie).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":8000", r))
}