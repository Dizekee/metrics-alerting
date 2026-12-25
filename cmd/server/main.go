package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/Dizekee/metrics-alerting.git/internal/config"
	"github.com/Dizekee/metrics-alerting.git/internal/handler"
	"github.com/Dizekee/metrics-alerting.git/internal/middleware"
	models "github.com/Dizekee/metrics-alerting.git/internal/model"
	"github.com/Dizekee/metrics-alerting.git/internal/service"
	"github.com/Dizekee/metrics-alerting.git/internal/storage"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func main() {
	cfg := config.ParseFlags()

	m := storage.NewMemStorage()
	s := service.NewService(m)
	h := handler.NewHandler(s)

	r := chi.NewRouter()

	r.Post("/update/{type}/{name}/{value}", h.UpdateMetric)
    r.Post("/update/", h.UpdateMetricJSON)
	r.Get("/value/{type}/{name}", h.GetMetric)
    r.Post("/value/", h.GetMetricJSON)
	r.Get("/", h.GetAllMetrics)
	r.Post("/", webhook)

	if err := run(r, cfg); err != nil {
		log.Fatal(err)
	}
}

func run(r http.Handler, cfg config.ServerConfig) error {
	if err := middleware.Initialize(cfg.LogLevel); err != nil {
		log.Fatal(err)
	}
	middleware.Log.Info("Running server", zap.String("address", cfg.RunAddr))
	return http.ListenAndServe(cfg.RunAddr, middleware.RequestLogger(middleware.GzipMiddleware(r)))
}

func webhook(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        middleware.Log.Debug("got request with bad method", zap.String("method", r.Method))
        w.WriteHeader(http.StatusMethodNotAllowed)
        return
    }
    
    middleware.Log.Debug("decoding request")
    var req models.Request
    dec := json.NewDecoder(r.Body)
    if err := dec.Decode(&req); err != nil {
        middleware.Log.Debug("cannot decode request JSON body", zap.Error(err))
        w.WriteHeader(http.StatusInternalServerError)
        return
    }
    
    if req.Request.Type != models.TypeSimpleUtterance {
        middleware.Log.Debug("unsupported request type", zap.String("type", req.Request.Type))
        w.WriteHeader(http.StatusUnprocessableEntity)
        return
    }
    
    resp := models.Response{
        Response: models.ResponsePayload{
            Text: "Извините, я пока ничего не умею",
        },
        Version: "1.0",
    }
    
    w.Header().Set("Content-Type", "application/json")
    
    enc := json.NewEncoder(w)
    if err := enc.Encode(resp); err != nil {
        middleware.Log.Debug("error encoding response", zap.Error(err))
        return
    }
    middleware.Log.Debug("sending HTTP 200 response")
}