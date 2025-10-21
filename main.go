package main

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/mux"
	"log"
	"math/rand"
	"net/http"
	"strconv"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
}

const ServerPort = ":8080"

var movies []Movie

func main() {
	r := mux.NewRouter()

	initMovies()
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movie", createMovie).Methods("POST")
	r.HandleFunc("/movie/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movie/{id}", deleteMovie).Methods("DELETE")

	fmt.Printf("Starting server at port %s\n", ServerPort)
	log.Fatal(http.ListenAndServe(ServerPort, r))
}

// * Delete a movie by its ID
func deleteMovie(writer http.ResponseWriter, request *http.Request) {
	setHeaders(writer)
	params := mux.Vars(request)

	for index, movie := range movies {
		if movie.ID == params["id"] {
			movies = append(movies[:index], movies[index+1:]...)
			break
		}
	}

	json.NewEncoder(writer).Encode(movies)
}

// * Update a movie by its ID
func updateMovie(writer http.ResponseWriter, request *http.Request) {
	setHeaders(writer)
	params := mux.Vars(request)

	for index, movie := range movies {
		if movie.ID == params["id"] {
			var movie Movie
			_ = json.NewDecoder(request.Body).Decode(&movie)
			movie.ID = params["id"]
			movies[index] = movie
			json.NewEncoder(writer).Encode(movie)
		}
	}

}

// * Create a new movie
func createMovie(writer http.ResponseWriter, request *http.Request) {
	setHeaders(writer)
	var movie Movie
	_ = json.NewDecoder(request.Body).Decode(&movie)
	movie.ID = strconv.Itoa(rand.Intn(10000000000))
	movies = append(movies, movie)
	json.NewEncoder(writer).Encode(movie)
}

// * Fetch a single movie by its ID
func getMovie(writer http.ResponseWriter, request *http.Request) {
	setHeaders(writer)
	params := mux.Vars(request)

	for _, movie := range movies {
		//movies = append(movies[])
		if movie.ID == params["id"] {
			if err := json.NewEncoder(writer).Encode(movie); err != nil {
				log.Fatal(err)
			}
			return
		}
	}
}

// * Fetch all available movies from the DB
func getMovies(writer http.ResponseWriter, request *http.Request) {
	setHeaders(writer)
	if err := json.NewEncoder(writer).Encode(movies); err != nil {
		log.Fatal(err)
	}
}

func initMovies() {
	movies = append(movies, Movie{
		ID:    "1",
		Isbn:  "345634",
		Title: "The Narrow Path",
		Director: &Director{
			Firstname: "",
			Lastname:  "",
		},
	})
}

func setHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}
