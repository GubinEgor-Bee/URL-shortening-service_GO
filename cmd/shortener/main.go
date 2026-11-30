package main

import (
	"github.com/go-chi/chi/v5"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"sync"
)

const (
	alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	idLength = 8
	baseURL  = "http://localhost:8080"
)

var (
	urls = make(map[string]string)
	mu   sync.RWMutex
)

func generateShortID() string {
	buf := make([]byte, idLength)
	for i := 0; i < idLength; i++ {
		ind := rand.IntN(len(alphabet))
		buf[i] = alphabet[ind]
	}
	return string(buf)

}

func handlePost(res http.ResponseWriter, req *http.Request) {
	rawBody, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, err.Error(), http.StatusBadRequest)
		return
	}
	defer req.Body.Close()

	body := string(rawBody)
	if _, err := url.ParseRequestURI(body); err != nil {
		http.Error(res, "invalid url", http.StatusBadRequest)
		return
	}

	id := generateShortID()

	mu.Lock()
	urls[id] = body
	mu.Unlock()

	res.Header().Set("Content-Type", "text/plain")
	res.WriteHeader(http.StatusCreated)
	res.Write([]byte(baseURL + "/" + id))

}

func handleGet(res http.ResponseWriter, req *http.Request) {
	id := req.PathValue("id")
	if id == "" {
		http.Error(res, "id is empty", http.StatusBadRequest)
		return
	}

	mu.RLock()
	url, ok := urls[id]
	mu.RUnlock()
	if !ok {
		http.Error(res, "id is not found", http.StatusBadRequest)
		return
	}

	http.Redirect(res, req, url, http.StatusTemporaryRedirect)
}

func newRouter() chi.Router {
	r := chi.NewRouter()
	r.Post("/", handlePost)
	r.Get("/{id}", handleGet)

	badRequest := func(res http.ResponseWriter, req *http.Request) {
		http.Error(res, "bad request", http.StatusBadRequest)
	}
	r.NotFound(badRequest)
	r.MethodNotAllowed(badRequest)
	return r
}

func main() {
	log.Fatal(http.ListenAndServe(":8080", newRouter()))
}
