package service

import (
	"testing"

	models "github.com/Dizekee/metrics-alerting.git/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateMetric(t *testing.T) {
    tests := []struct {
        name        string
        metricType  string
        metricName  string
        metricValue string
        wantErr     error
    }{
        {
            name:        "valid counter",
            metricType:  models.Counter,
            metricName:  "PollCount",
            metricValue: "100",
            wantErr:     nil,
        },
        {
            name:        "valid gauge",
            metricType:  models.Gauge,
            metricName:  "Alloc",
            metricValue: "3.14",
            wantErr:     nil,
        },
        {
            name:        "empty metric name",
            metricType:  models.Counter,
            metricName:  "",
            metricValue: "100",
            wantErr:     ErrEmptyMetricName,
        },
        {
            name:        "invalid counter value",
            metricType:  models.Counter,
            metricName:  "PollCount",
            metricValue: "abc",
            wantErr:     ErrInvalidMetricValue,
        },
        {
            name:        "invalid gauge value",
            metricType:  models.Gauge,
            metricName:  "Alloc",
            metricValue: "abc",
            wantErr:     ErrInvalidMetricValue,
        },
        {
            name:        "unknown metric type",
            metricType:  "unknown",
            metricName:  "TestMetric",
            metricValue: "100",
            wantErr:     ErrInvalidMetricType,
        },
        {
            name:        "empty metric value",
            metricType:  models.Counter,
            metricName:  "PollCount",
            metricValue: "",
            wantErr:     ErrInvalidMetricValue,
        },
        {
            name:        "float counter value",
            metricType:  models.Counter,
            metricName:  "PollCount",
            metricValue: "3.14",
            wantErr:     ErrInvalidMetricValue,
        },
    }

    for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            storage := models.NewMemStorage()
            s := NewService(storage)

            err := s.UpdateMetric(
                test.metricType,
                test.metricName,
                test.metricValue,
            )

            if test.wantErr != nil {
                require.ErrorIs(t, err, test.wantErr)

                gauges, counters := storage.Snapshot()
                assert.Empty(t, gauges)
                assert.Empty(t, counters)
                return
            }

            require.NoError(t, err)

            switch test.metricType {
            case models.Counter:
                value, found := storage.GetCounter(test.metricName)

                require.True(t, found)
                assert.Equal(t, int64(100), value)

            case models.Gauge:
                value, found := storage.GetGauge(test.metricName)

                require.True(t, found)
                assert.Equal(t, float64(3.14), value)
            }
        })
    }
}

func TestUpdateCounter(t *testing.T) {
    storage := models.NewMemStorage()
    s := NewService(storage)

    err := s.UpdateMetric(models.Counter, "PollCount", "10")
    require.NoError(t, err)

    err = s.UpdateMetric(models.Counter, "PollCount", "20")
    require.NoError(t, err)

    err = s.UpdateMetric(models.Counter, "PollCount", "30")
    require.NoError(t, err)

    value, found := storage.GetCounter("PollCount")

    require.True(t, found)
    assert.Equal(t, int64(60), value)
}

func TestUpdateGauge(t *testing.T) {
    storage := models.NewMemStorage()
    s := NewService(storage)

    err := s.UpdateMetric(models.Gauge, "Alloc", "10.5")
    require.NoError(t, err)

    err = s.UpdateMetric(models.Gauge, "Alloc", "20.5")
    require.NoError(t, err)

    err = s.UpdateMetric(models.Gauge, "Alloc", "30.5")
    require.NoError(t, err)

    value, found := storage.GetGauge("Alloc")

    require.True(t, found)
    assert.Equal(t, float64(30.5), value)
}

func TestGetMetric(t *testing.T) {
    tests := []struct {
        name       string
        metricType string
        metricName string
        wantValue  string
        wantErr    error
    }{
        {
            name:       "get counter",
            metricType: models.Counter,
            metricName: "PollCount",
            wantValue:  "100",
            wantErr:    nil,
        },
        {
            name:       "get gauge",
            metricType: models.Gauge,
            metricName: "Alloc",
            wantValue:  "3.14",
            wantErr:    nil,
        },
        {
            name:       "counter not found",
            metricType: models.Counter,
            metricName: "UnknownCounter",
            wantValue:  "",
            wantErr:    ErrMetricNotFound,
        },
        {
            name:       "gauge not found",
            metricType: models.Gauge,
            metricName: "UnknownGauge",
            wantValue:  "",
            wantErr:    ErrMetricNotFound,
        },
        {
            name:       "empty metric name",
            metricType: models.Counter,
            metricName: "",
            wantValue:  "",
            wantErr:    ErrEmptyMetricName,
        },
        {
            name:       "unknown metric type",
            metricType: "unknown",
            metricName: "PollCount",
            wantValue:  "",
            wantErr:    ErrInvalidMetricType,
        },
        {
            name:       "wrong metric type",
            metricType: models.Gauge,
            metricName: "PollCount",
            wantValue:  "",
            wantErr:    ErrMetricNotFound,
        },
    }

    for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            storage := models.NewMemStorage()

            storage.AddCounter("PollCount", 100)
            storage.SetGauge("Alloc", 3.14)

            s := NewService(storage)

            value, err := s.GetMetric(
                test.metricType,
                test.metricName,
            )

            if test.wantErr != nil {
                require.ErrorIs(t, err, test.wantErr)
            } else {
                require.NoError(t, err)
            }

            assert.Equal(t, test.wantValue, value)
        })
    }
}

func TestGetAllMetrics(t *testing.T) {
    storage := models.NewMemStorage()
    s := NewService(storage)

    storage.AddCounter("PollCount", 100)
    storage.AddCounter("Requests", 200)

    storage.SetGauge("Alloc", 3.14)
    storage.SetGauge("Sys", 25.5)

    gauges, counters := s.GetAllMetrics()

    wantGauges := map[string]float64{
        "Alloc": 3.14,
        "Sys":   25.5,
    }

    wantCounters := map[string]int64{
        "PollCount": 100,
        "Requests":  200,
    }

    assert.Equal(t, wantGauges, gauges)
    assert.Equal(t, wantCounters, counters)
}