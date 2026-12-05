package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Dizekee/metrics-alerting.git/internal/service"
	"github.com/go-chi/chi/v5"
)

type MetricService interface {
    UpdateMetric(metricType, metricName, metricValue string) error
    GetMetric(metricType, metricName string) (string, error)
    GetAllMetrics() (map[string]float64, map[string]int64)
}

type Handler struct {
	service MetricService
}

func NewHandler(service MetricService) *Handler {
	return &Handler{service: service}
}

type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lr *loggingResponseWriter) WriteHeader(code int) {
	lr.statusCode = code
	lr.ResponseWriter.WriteHeader(code)
}

func (h *Handler) UpdateMetric(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-type")
	if ct != "" && !strings.HasPrefix(ct, "text/plain") {
		http.Error(w, "Content-Type must be text/plain", http.StatusUnsupportedMediaType)
		return
	}

	metricType := chi.URLParam(r, "type")
	metricName := chi.URLParam(r, "name")
	metricValue := chi.URLParam(r, "value")

	if err := h.service.UpdateMetric(metricType, metricName, metricValue); err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) GetMetric(w http.ResponseWriter, r *http.Request) {
	metricType := chi.URLParam(r, "type")
	metricName := chi.URLParam(r, "name")

	valueStr, err := h.service.GetMetric(metricType, metricName)
	
	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(valueStr))
}

func (h *Handler) GetAllMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	gauges, counters := h.service.GetAllMetrics()

	_, _ = w.Write([]byte("<html><body><h1></h1><ul>"))

	for name, value := range gauges {
		_, _ = fmt.Fprintf(w, "<li>gauge %s: %v</li>\n", name, value)
	}

	for name, value := range counters {
		_, _ = fmt.Fprintf(w, "<li>counter %s: %v</li>\n", name, value)
	}

	_, _ = w.Write([]byte("</ul></body></html>"))
}

func writeError(w http.ResponseWriter, err error) {
    switch {
    case errors.Is(err, service.ErrEmptyMetricName):
        http.Error(w, err.Error(), http.StatusNotFound)

    case errors.Is(err, service.ErrInvalidMetricType):
        http.Error(w, err.Error(), http.StatusBadRequest)

    case errors.Is(err, service.ErrInvalidMetricValue):
        http.Error(w, err.Error(), http.StatusBadRequest)

    case errors.Is(err, service.ErrMetricNotFound):
        http.Error(w, err.Error(), http.StatusNotFound)

    default:
        http.Error(w, "internal server error", http.StatusInternalServerError)
    }
}