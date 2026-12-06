package routes

import (
	"crypto/subtle"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func Metrics(route *routing.Router, cfg *config.Config) {
	token := config.ReadEnv(cfg.App.BasePath).String("PROMETHEUS_METRICS_TOKEN", "")
	metricsHandler := promhttp.Handler()

	route.Handle("GET /metrics", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		metricsHandler.ServeHTTP(w, r)
	}))
}
