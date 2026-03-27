package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Go + Nginx Docker working (Mux)"))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("OK"))
}

var (
	HTTPRequestTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "api_http_request_total",
		Help: "Total number of requests processed by the API",
	}, []string{"path", "status"})

	HTTPRequestErrorTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "api_http_request_error_total",
		Help: "Total number of errors returned by the API",
	}, []string{"path", "status"})
)

// Custom registry (without default Go metrics)
var customRegistry = prometheus.NewRegistry()

// Register metrics with custom registry
func init() {
	customRegistry.MustRegister(HTTPRequestTotal, HTTPRequestErrorTotal)
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/", home).Methods("GET")

	r.HandleFunc("/health", health).Methods("GET")

	r.Handle(
		"/metrics",
		promhttp.HandlerFor(customRegistry, promhttp.HandlerOpts{}),
	)

	log.Println("Server running on :8080")

	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
