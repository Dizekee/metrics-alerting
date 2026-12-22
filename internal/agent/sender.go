package agent

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"net/http"
)

type Sender struct {
	url    string
	client *http.Client
}

func NewSender(url string, client *http.Client) *Sender {
	return &Sender{url: url, client: client}
}

func (s *Sender) SendCounter(name string, value int64) error {
	val := value
	metric := Metrics{
		ID: name,
		MType: "counter",
		Delta: &val,
	}

	return s.sendJSON("/update/", metric)
}

func (s *Sender) SendGauge(name string, value float64) error {
	val := value
	metric := Metrics{
		ID: name,
		MType: "gauge",
		Value: &val,
	}

	return s.sendJSON("/update/", metric)
}

func (s *Sender) sendJSON(path string, metic Metrics) error {
	met, err := json.Marshal(metic)
	if err != nil {
		return fmt.Errorf("marshal struct: %w", err)
	}
	return s.post(s.url+path, "application/json", met)
}

func (s *Sender) post(url, contentType string, body []byte) error {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)

	if _, err := gz.Write(body); err != nil {
		return fmt.Errorf("gzip write: %w", err)
	}
	gz.Close()

	req, err := http.NewRequest(http.MethodPost, url, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Content-Encoding", "gzip")
	req.Header.Set("Accept-Encoding", "gzip")

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d for %s", resp.StatusCode, url)
	}
	return nil
}
