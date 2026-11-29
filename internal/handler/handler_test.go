package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	models "github.com/Dizekee/metrics-alerting.git/internal/model"
	"github.com/Dizekee/metrics-alerting.git/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateMetric(t *testing.T) {
    type want struct {
        code     int
        response string
    }

    tests := []struct {
        name        string
        method      string
        url         string
        contentType string
        want        want
    }{
        {
            name:        "counter ok",
            method:      http.MethodPost,
            url:         "/update/counter/testCounter/527",
            contentType: "text/plain",
            want: want{
                code:     http.StatusOK,
                response: "",
            },
        },
        {
            name:        "gauge ok",
            method:      http.MethodPost,
            url:         "/update/gauge/testGauge/3.14",
            contentType: "text/plain",
            want: want{
                code:     http.StatusOK,
                response: "",
            },
        },
        {
            name:        "method not allowed",
            method:      http.MethodGet,
            url:         "/update/counter/testCounter/527",
            contentType: "text/plain",
            want: want{
                code:     http.StatusMethodNotAllowed,
                response: "",
            },
        },
        {
            name:        "wrong content-type",
            method:      http.MethodPost,
            url:         "/update/counter/testCounter/527",
            contentType: "application/json",
            want: want{
                code:     http.StatusUnsupportedMediaType,
                response: "Content-Type must be text/plain\n",
            },
        },
        {
            name:        "invalid counter value",
            method:      http.MethodPost,
            url:         "/update/counter/testCounter/abc",
            contentType: "text/plain",
            want: want{
                code:     http.StatusBadRequest,
                response: service.ErrInvalidMetricValue.Error() + "\n",
            },
        },
        {
            name:        "invalid gauge value",
            method:      http.MethodPost,
            url:         "/update/gauge/testGauge/abc",
            contentType: "text/plain",
            want: want{
                code:     http.StatusBadRequest,
                response: service.ErrInvalidMetricValue.Error() + "\n",
            },
        },
        {
            name:        "unknown metric type",
            method:      http.MethodPost,
            url:         "/update/unknown/testMetric/1",
            contentType: "text/plain",
            want: want{
                code:     http.StatusBadRequest,
                response: service.ErrInvalidMetricType.Error() + "\n",
            },
        },
        {
            name:        "empty metric name",
            method:      http.MethodPost,
            url:         "/update/counter//527",
            contentType: "text/plain",
            want: want{
                code:     http.StatusNotFound,
                response: "metric name is required\n",
            },
        },
    }

    for _, test := range tests {
        t.Run(test.name, func(t *testing.T) {
            storage := models.NewMemStorage()
            metricService := service.NewService(storage)
            h := NewHandler(metricService)

            r := chi.NewRouter()
            r.Post("/update/{type}/{name}/{value}", h.UpdateMetric)

            req := httptest.NewRequest(test.method, test.url, nil)

            if test.contentType != "" {
                req.Header.Set("Content-Type", test.contentType)
            }

            w := httptest.NewRecorder()

            r.ServeHTTP(w, req)

            res := w.Result()
            defer res.Body.Close()

            assert.Equal(t, test.want.code, res.StatusCode)

            resBody, err := io.ReadAll(res.Body)
            require.NoError(t, err)

            assert.Equal(t, test.want.response, string(resBody))
        })
    }
}