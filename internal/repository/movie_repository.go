package repository

import "github.com/manishchandrapaneru/movie-crud/internal/model"

var movies []model.Movie

func GetAll() []model.Movie {
	return movies
}

func GetByID(id string) *model.Movie {
	for _, m := range movies {
		if m.ID == id {
			return &m
		}
	}
	return nil
}

func Create(movie model.Movie) model.Movie {
	movies = append(movies, movie)
	return movie
}

func Delete(id string) []model.Movie {
	for i, m := range movies {
		if m.ID == id {
			movies = append(movies[:i], movies[i+1:]...)
			break
		}
	}
	return movies
}

func Update(id string, movie model.Movie) *model.Movie {
	for i, m := range movies {
		if m.ID == id {
			movie.ID = id
			movies[i] = movie
			return &movie
		}
	}
	return nil
}