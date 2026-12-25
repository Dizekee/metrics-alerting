package service

import (
	"testing"

	"github.com/Dizekee/metrics-alerting.git/internal/storage"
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
            metricType:  storage.Counter,
            metricName:  "PollCount",
            metricValue: "100",
            wantErr:     nil,
        },
        {
            name:        "valid gauge",
            metricType:  storage.Gauge,
            metricName:  "Alloc",
            metricValue: "3.14",
            wantErr:     nil,
        },
        {
            name:        "empty metric name",
            metricType:  storage.Counter,
            metricName:  "",
            metricValue: "100",
            wantErr:     ErrEmptyMetricName,
        },
        {
            name:        "invalid counter value",
            metricType:  storage.Counter,
            metricName:  "PollCount",
            metricValue: "abc",
            wantErr:     ErrInvalidMetricValue,
        },
        {
            name:        "invalid gauge value",
            metricType:  storage.Gauge,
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
            metricType:  storage.Counter,
            metricName:  "PollCount",
            metricValue: "",
            wantErr:     ErrInvalidMetricValue,
        },
        {
            name:        "float counter value",
            metricType:  storage.Counter,
            metricName:  "PollCount",
            metricValue: "3.14",
            wantErr:     ErrInvalidMetricValue,
        },
    }

    for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            st := storage.NewMemStorage()
            s := NewService(st)

            err := s.UpdateMetric(
                test.metricType,
                test.metricName,
                test.metricValue,
            )

            if test.wantErr != nil {
                require.ErrorIs(t, err, test.wantErr)

                gauges, counters := st.Snapshot()
                assert.Empty(t, gauges)
                assert.Empty(t, counters)
                return
            }

            require.NoError(t, err)

            switch test.metricType {
            case storage.Counter:
                value, found := st.GetCounter(test.metricName)

                require.True(t, found)
                assert.Equal(t, int64(100), value)

            case storage.Gauge:
                value, found := st.GetGauge(test.metricName)

                require.True(t, found)
                assert.Equal(t, float64(3.14), value)
            }
        })
    }
}

func TestUpdateCounter(t *testing.T) {
    st := storage.NewMemStorage()
    s := NewService(st)

    err := s.UpdateMetric(storage.Counter, "PollCount", "10")
    require.NoError(t, err)

    err = s.UpdateMetric(storage.Counter, "PollCount", "20")
    require.NoError(t, err)

    err = s.UpdateMetric(storage.Counter, "PollCount", "30")
    require.NoError(t, err)

    value, found := st.GetCounter("PollCount")

    require.True(t, found)
    assert.Equal(t, int64(60), value)
}

func TestUpdateGauge(t *testing.T) {
    st := storage.NewMemStorage()
    s := NewService(st)

    err := s.UpdateMetric(storage.Gauge, "Alloc", "10.5")
    require.NoError(t, err)

    err = s.UpdateMetric(storage.Gauge, "Alloc", "20.5")
    require.NoError(t, err)

    err = s.UpdateMetric(storage.Gauge, "Alloc", "30.5")
    require.NoError(t, err)

    value, found := st.GetGauge("Alloc")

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
            metricType: storage.Counter,
            metricName: "PollCount",
            wantValue:  "100",
            wantErr:    nil,
        },
        {
            name:       "get gauge",
            metricType: storage.Gauge,
            metricName: "Alloc",
            wantValue:  "3.14",
            wantErr:    nil,
        },
        {
            name:       "counter not found",
            metricType: storage.Counter,
            metricName: "UnknownCounter",
            wantValue:  "",
            wantErr:    ErrMetricNotFound,
        },
        {
            name:       "gauge not found",
            metricType: storage.Gauge,
            metricName: "UnknownGauge",
            wantValue:  "",
            wantErr:    ErrMetricNotFound,
        },
        {
            name:       "empty metric name",
            metricType: storage.Counter,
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
            metricType: storage.Gauge,
            metricName: "PollCount",
            wantValue:  "",
            wantErr:    ErrMetricNotFound,
        },
    }

    for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            storage := storage.NewMemStorage()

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
    storage := storage.NewMemStorage()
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