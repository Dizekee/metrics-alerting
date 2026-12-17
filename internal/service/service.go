package service

import (
	"strconv"

	models "github.com/Dizekee/metrics-alerting.git/internal/model"
	"github.com/Dizekee/metrics-alerting.git/internal/storage"
)

type Storage interface {
	SetGauge(name string, value float64)
	AddCounter(name string, value int64)
	GetCounter(name string) (int64, bool)
	GetGauge(name string) (float64, bool)
	Snapshot() (map[string]float64, map[string]int64)
}

type Service struct {
	storage Storage
}

func NewService(storage Storage) *Service {
    return &Service{ storage: storage }
}

func (s *Service) UpdateMetric(metricType string, metricName string, metricValue string) error {
	if metricName == "" {
        return ErrEmptyMetricName
    }

    switch metricType {
    case storage.Counter:
        value, err := strconv.ParseInt(metricValue, 10, 64)
        if err != nil {
            return ErrInvalidMetricValue
        }

        s.storage.AddCounter(metricName, value)

    case storage.Gauge:
        value, err := strconv.ParseFloat(metricValue, 64)
        if err != nil {
            return ErrInvalidMetricValue
        }

        s.storage.SetGauge(metricName, value)

    default:
        return ErrInvalidMetricType
    }

    return nil
}

func (s *Service) UpdateMetricJSON(metric models.Metrics) error {
	if metric.ID == "" {
        return ErrEmptyMetricName
    }
    if metric.MType == "" {
        return ErrInvalidMetricType
    }

    switch metric.MType {
    case storage.Counter:
        if metric.Delta == nil {
            return ErrInvalidMetricValue
        }
        s.storage.AddCounter(metric.ID, *metric.Delta)

    case storage.Gauge:
        if metric.Value == nil {
            return ErrInvalidMetricValue
        }
        s.storage.SetGauge(metric.ID, *metric.Value)

    default:
        return ErrInvalidMetricType
    }

    return nil
}

func (s *Service) GetMetric(metricType string, metricName string) (string, error) {
    if metricName == "" {
        return "", ErrEmptyMetricName
    }

    switch metricType {
    case storage.Counter:
        value, found := s.storage.GetCounter(metricName)
        if !found {
            return "", ErrMetricNotFound
        }

        return strconv.FormatInt(value, 10), nil

    case storage.Gauge:
        value, found := s.storage.GetGauge(metricName)
        if !found {
            return "", ErrMetricNotFound
        }

        return strconv.FormatFloat(value, 'f', -1, 64), nil

    default:
        return "", ErrInvalidMetricType
    }
}

func (s *Service) GetMetricJSON(metric *models.Metrics) error {
    if metric.ID == "" {
        return ErrEmptyMetricName
    }
    if metric.MType == "" {
        return ErrInvalidMetricType
    }

    switch metric.MType {
    case storage.Counter:
        value, ok := s.storage.GetCounter(metric.ID)
        if !ok {
            return ErrMetricNotFound
        }
        metric.Delta = &value
    
    case storage.Gauge:
        value, ok := s.storage.GetGauge(metric.ID)
        if !ok {
            return ErrMetricNotFound
        }
        metric.Value = &value

    default:
        return ErrInvalidMetricType
    }
    return nil
}

func (s *Service) GetAllMetrics() (map[string]float64, map[string]int64) {
    return s.storage.Snapshot()
}