package agent

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func readBody(t *testing.T, r *http.Request) []byte {
	t.Helper()
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if r.Header.Get("Content-Encoding") == "gzip" {
		gz, err := gzip.NewReader(bytes.NewReader(raw))
		if err != nil {
			t.Fatalf("gzip reader: %v", err)
		}
		defer gz.Close()
		raw, err = io.ReadAll(gz)
		if err != nil {
			t.Fatalf("gzip read: %v", err)
		}
	}
	return raw
}

func TestSender_post(t *testing.T) {
	var gotContentType, gotContentEncoding, gotAcceptEncoding string
	var gotBody []byte

	okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		gotContentEncoding = r.Header.Get("Content-Encoding")
		gotAcceptEncoding = r.Header.Get("Accept-Encoding")
		gotBody = readBody(t, r)
		w.WriteHeader(http.StatusOK)
	}))
	defer okServer.Close()

	badRequestServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer badRequestServer.Close()

	internalErrorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer internalErrorServer.Close()

	tests := []struct {
		name string

		url         string
		contentType string
		body        []byte
		wantErr     bool
	}{
		{
			name:        "successful request",
			url:         okServer.URL + "/update/",
			contentType: "application/json",
			body:        []byte(`{"id":"PollCount","type":"counter","delta":1}`),
			wantErr:     false,
		},
		{
			name:        "bad request status",
			url:         badRequestServer.URL + "/update/",
			contentType: "application/json",
			body:        []byte(`{"id":"Alloc","type":"gauge","value":1.5}`),
			wantErr:     true,
		},
		{
			name:        "internal server error status",
			url:         internalErrorServer.URL + "/update/",
			contentType: "application/json",
			body:        []byte(`{"id":"PollCount","type":"counter","delta":1}`),
			wantErr:     true,
		},
		{
			name:        "invalid URL",
			url:         "http://[::1]:namedport/update/",
			contentType: "application/json",
			body:        []byte(`{}`),
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSender(okServer.URL, okServer.Client())

			err := s.post(tt.url, tt.contentType, tt.body)

			if err != nil {
				if !tt.wantErr {
					t.Errorf("post() failed: %v", err)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("post() succeeded unexpectedly")
			}

			// Проверяем заголовки и тело только для успешного кейса
			if tt.name == "successful request" {
				if gotContentType != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", gotContentType)
				}
				if gotContentEncoding != "gzip" {
					t.Errorf("Content-Encoding = %q, want gzip", gotContentEncoding)
				}
				if gotAcceptEncoding != "gzip" {
					t.Errorf("Accept-Encoding = %q, want gzip", gotAcceptEncoding)
				}
				if string(gotBody) != string(tt.body) {
					t.Errorf("body = %s, want %s", gotBody, tt.body)
				}
			}
		})
	}
}

func TestSender_SendCounter(t *testing.T) {
	var gotID, gotType string
	var gotDelta *int64
	var gotValue *float64

	okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := readBody(t, r)
		var m Metrics
		if err := json.Unmarshal(body, &m); err != nil {
			t.Errorf("unmarshal metrics: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotID, gotType, gotDelta, gotValue = m.ID, m.MType, m.Delta, m.Value
		w.WriteHeader(http.StatusOK)
	}))
	defer okServer.Close()

	errorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errorServer.Close()

	tests := []struct {
		name       string
		url        string
		client     *http.Client
		metricName string
		value      int64
		wantErr    bool
	}{
		{
			name:       "successful counter request",
			url:        okServer.URL,
			client:     okServer.Client(),
			metricName: "PollCount",
			value:      42,
			wantErr:    false,
		},
		{
			name:       "zero value counter",
			url:        okServer.URL,
			client:     okServer.Client(),
			metricName: "ZeroCounter",
			value:      0,
			wantErr:    false,
		},
		{
			name:       "server returns internal error",
			url:        errorServer.URL,
			client:     errorServer.Client(),
			metricName: "PollCount",
			value:      1,
			wantErr:    true,
		},
		{
			name:       "invalid base URL",
			url:        "http://[::1]:namedport",
			client:     okServer.Client(),
			metricName: "PollCount",
			value:      1,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSender(tt.url, tt.client)

			err := s.SendCounter(tt.metricName, tt.value)

			if err != nil {
				if !tt.wantErr {
					t.Errorf("SendCounter() failed: %v", err)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("SendCounter() succeeded unexpectedly")
			}

			if tt.url == okServer.URL {
				if gotID != tt.metricName {
					t.Errorf("ID = %q, want %q", gotID, tt.metricName)
				}
				if gotType != "counter" {
					t.Errorf("MType = %q, want counter", gotType)
				}
				if gotDelta == nil || *gotDelta != tt.value {
					t.Errorf("Delta = %v, want %d", gotDelta, tt.value)
				}
				if gotValue != nil {
					t.Errorf("Value = %v, want nil (omitempty should drop it)", *gotValue)
				}
			}
		})
	}
}

func TestSender_SendGauge(t *testing.T) {
	var gotID, gotType string
	var gotDelta *int64
	var gotValue *float64

	okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := readBody(t, r)
		var m Metrics
		if err := json.Unmarshal(body, &m); err != nil {
			t.Errorf("unmarshal metrics: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotID, gotType, gotDelta, gotValue = m.ID, m.MType, m.Delta, m.Value
		w.WriteHeader(http.StatusOK)
	}))
	defer okServer.Close()

	badRequestServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer badRequestServer.Close()

	internalErrorServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer internalErrorServer.Close()

	tests := []struct {
		name       string
		url        string
		client     *http.Client
		metricName string
		value      float64
		wantErr    bool
	}{
		{
			name:       "successful gauge request",
			url:        okServer.URL,
			client:     okServer.Client(),
			metricName: "Alloc",
			value:      123.456,
			wantErr:    false,
		},
		{
			name:       "zero value gauge",
			url:        okServer.URL,
			client:     okServer.Client(),
			metricName: "GCCPUFraction",
			value:      0,
			wantErr:    false,
		},
		{
			name:       "bad request status",
			url:        badRequestServer.URL,
			client:     badRequestServer.Client(),
			metricName: "Alloc",
			value:      1.5,
			wantErr:    true,
		},
		{
			name:       "internal server error status",
			url:        internalErrorServer.URL,
			client:     internalErrorServer.Client(),
			metricName: "Alloc",
			value:      1.5,
			wantErr:    true,
		},
		{
			name:       "invalid base URL",
			url:        "http://[::1]:namedport",
			client:     okServer.Client(),
			metricName: "Alloc",
			value:      1.5,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSender(tt.url, tt.client)

			err := s.SendGauge(tt.metricName, tt.value)

			if err != nil {
				if !tt.wantErr {
					t.Errorf("SendGauge() failed: %v", err)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("SendGauge() succeeded unexpectedly")
			}

			if tt.url == okServer.URL {
				if gotID != tt.metricName {
					t.Errorf("ID = %q, want %q", gotID, tt.metricName)
				}
				if gotType != "gauge" {
					t.Errorf("MType = %q, want gauge", gotType)
				}
				if gotValue == nil || *gotValue != tt.value {
					t.Errorf("Value = %v, want %v", gotValue, tt.value)
				}
				if gotDelta != nil {
					t.Errorf("Delta = %v, want nil (omitempty should drop it)", *gotDelta)
				}
			}
		})
	}
}