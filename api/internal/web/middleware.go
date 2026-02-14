package web

import (
	"net/http"

	log "github.com/sirupsen/logrus"
)

const (
	AuthContextKey = "context"
)

type statusRecorder struct {
	statusCode int
	http.ResponseWriter
}

func (z *statusRecorder) WriteHeader(statusCode int) {
	z.statusCode = statusCode
	z.ResponseWriter.WriteHeader(statusCode)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := statusRecorder{ResponseWriter: w, statusCode: http.StatusOK} // default to 200 because it isn't called if there is no error
		next.ServeHTTP(&rec, r)
		log.Infof("Request: [%s] %s - %d ", r.Method, r.URL.Path, rec.statusCode)
	})
}

func errorHandlerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Error("Error: ", err)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		next.ServeHTTP(w, r)
	})
}

func authMiddleware(secretKey []byte, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		// ctx := context.WithValue(r.Context(), AuthContextKey, token)
		next.ServeHTTP(w, r)
	})
}
