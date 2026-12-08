package main

import (
	"log"
	"net/http"

	"github.com/Dizekee/metrics-alerting.git/internal/config"
	"github.com/Dizekee/metrics-alerting.git/internal/handler"
	"github.com/Dizekee/metrics-alerting.git/internal/logger"
	models "github.com/Dizekee/metrics-alerting.git/internal/model"
	"github.com/Dizekee/metrics-alerting.git/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

func main() {
	cfg := config.ParseFlags()

	m := models.NewMemStorage()
	s := service.NewService(m)
	h := handler.NewHandler(s)

	r := chi.NewRouter()

	r.Post("/update/{type}/{name}/{value}", h.UpdateMetric)
	r.Get("/value/{type}/{name}", h.GetMetric)
	r.Get("/", h.GetAllMetrics)
	r.Post("/", webhook)

	if err := run(r, cfg); err != nil {
		log.Fatal(err)
	}
}

func run(r http.Handler, cfg config.ServerConfig) error {
	if err := logger.Initialize(cfg.LogLevel); err != nil {
		log.Fatal(err)
	}
	logger.Log.Info("Running server", zap.String("address", cfg.RunAddr))
	return http.ListenAndServe(cfg.RunAddr, logger.RequestLogger(r))
}

func webhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_, _ = w.Write([]byte(`
      {
        "response": {
          "text": "Извините, я пока ничего не умею"
        },
        "version": "1.0"
      }
    `))
}
