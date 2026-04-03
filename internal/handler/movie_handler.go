package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/manishchandrapaneru/movie-crud/internal/model"
	"github.com/manishchandrapaneru/movie-crud/internal/service"
)

func GetMovies(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(service.GetMovies())
}

func GetMovie(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	movie := service.GetMovie(id)
	json.NewEncoder(w).Encode(movie)
}

func CreateMovie(w http.ResponseWriter, r *http.Request) {
	var movie model.Movie
	json.NewDecoder(r.Body).Decode(&movie)
	json.NewEncoder(w).Encode(service.CreateMovie(movie))
}

func DeleteMovie(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	json.NewEncoder(w).Encode(service.DeleteMovie(id))
}

func UpdateMovie(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var movie model.Movie
	json.NewDecoder(r.Body).Decode(&movie)
	json.NewEncoder(w).Encode(service.UpdateMovie(id, movie))
}