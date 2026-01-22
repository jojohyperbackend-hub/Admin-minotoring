package middlewares

import "net/http"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// placeholder, nanti bisa cek JWT atau session
		next.ServeHTTP(w, r)
	})
}
