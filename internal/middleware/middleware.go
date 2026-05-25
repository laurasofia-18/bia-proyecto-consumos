package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logger es un middleware que registra el método, ruta, código de estado y latencia de cada petición.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		log.Printf("[%s] %s %d %s", r.Method, r.URL.Path, rw.status, time.Since(start))
	})
}

// Recovery es un middleware que captura panics y retorna una respuesta JSON con error 500,
// evitando que el servidor se caiga por errores inesperados.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v", err)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte(`{"error":"internal server error"}`))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// responseWriter envuelve http.ResponseWriter para capturar el código de estado de la respuesta.
type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}
