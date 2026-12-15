package main

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/GubinEgor-Bee/URL-shortening-service_GO/internal/config"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

const (
	alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	idLength = 8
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

func handlePost(baseAdr string) http.HandlerFunc {
	return func(res http.ResponseWriter, req *http.Request) {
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
		res.Write([]byte(baseAdr + "/" + id))

	}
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

type Request struct {
	URL string `json:"url"`
}

type Response struct {
	Result string `json:"result"`
}

func handlePostAPI(baseAdr string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		var request Request
		var response Response

		defer req.Body.Close()
		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err = json.Unmarshal(body, &request); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		shortID := generateShortID()

		mu.Lock()
		urls[shortID] = request.URL
		mu.Unlock()

		response.Result = baseAdr + "/" + shortID
		resp, err := json.Marshal(response)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write(resp)
	}
}

func newRouter(baseAdr string) chi.Router {
	r := chi.NewRouter()
	r.Use(WithLogging)
	r.Use(gzipHandle)
	r.Post("/", handlePost(baseAdr))
	r.Get("/{id}", handleGet)
	r.Post("/api/shorten", handlePostAPI(baseAdr))

	badRequest := func(res http.ResponseWriter, req *http.Request) {
		http.Error(res, "bad request", http.StatusBadRequest)
	}
	r.NotFound(badRequest)
	r.MethodNotAllowed(badRequest)
	return r
}

// Логирование

var sugar zap.SugaredLogger

type (
	responseData struct {
		status int
		size   int
	}

	loggingResponseWriter struct {
		http.ResponseWriter
		responseData *responseData
	}
)

func (r *loggingResponseWriter) Write(b []byte) (int, error) {
	size, err := r.ResponseWriter.Write(b)
	r.responseData.size += size
	return size, err
}

func (r *loggingResponseWriter) WriteHeader(statuscode int) {
	r.ResponseWriter.WriteHeader(statuscode)
	r.responseData.status = statuscode
}

func WithLogging(h http.Handler) http.Handler {
	logFn := func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		responseData := &responseData{
			status: 0,
			size:   0,
		}
		lw := loggingResponseWriter{
			ResponseWriter: w,
			responseData:   responseData,
		}

		h.ServeHTTP(&lw, r)
		duration := time.Since(start)

		sugar.Infoln(
			"uri", r.RequestURI,
			"method", r.Method,
			"status", responseData.status, // получаем перехваченный код статуса ответа
			"duration", duration,
			"size", responseData.size,
		)
	}
	return http.HandlerFunc(logFn)
}

type gzipWriter struct {
	http.ResponseWriter
	Writer io.Writer
}

func (w gzipWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

func gzipHandle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentEncoding := r.Header.Get("Content-Encoding")
		if strings.Contains(contentEncoding, "gzip") {
			data, err := gzip.NewReader(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			r.Body = data
			defer data.Close()
		}

		acceptEncoding := r.Header.Get("Accept-Encoding")
		if strings.Contains(acceptEncoding, "gzip") {
			gz, err := gzip.NewWriterLevel(w, gzip.BestSpeed)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			defer gz.Close()
			w.Header().Set("Content-Encoding", "gzip")
			next.ServeHTTP(gzipWriter{ResponseWriter: w, Writer: gz}, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	sugar = *logger.Sugar()

	cfg := config.Parse()
	log.Fatal(http.ListenAndServe(cfg.RunAddress, newRouter(cfg.BaseAddress)))
}
