package service

import (
	"strconv"
	"math/rand"
	"github.com/manishchandrapaneru/movie-crud/internal/model"
	"github.com/manishchandrapaneru/movie-crud/internal/repository"
)

func GetMovies() []model.Movie {
	return repository.GetAll()
}

func GetMovie(id string) *model.Movie {
	return repository.GetByID(id)
}

func CreateMovie(movie model.Movie) model.Movie {
	movie.ID = strconv.Itoa(rand.Intn(1000))
	return repository.Create(movie)
}

func DeleteMovie(id string) []model.Movie {
	return repository.Delete(id)
}

func UpdateMovie(id string, movie model.Movie) *model.Movie {
	return repository.Update(id, movie)
}