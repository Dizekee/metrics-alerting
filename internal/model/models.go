package models

const (
    TypeSimpleUtterance = "SimpleUtterance"
)

type Metrics struct {
	ID    string   `json:"id"`
	MType string   `json:"type"`
	Delta *int64   `json:"delta,omitempty"`
	Value *float64 `json:"value,omitempty"`
	Hash  string   `json:"hash,omitempty"`
}

type Request struct {
    Request SimpleUtterance `json:"request"`
    Version string          `json:"version"`
}

type SimpleUtterance struct {
    Type    string `json:"type"`
    Command string `json:"command"`
}

type Response struct {
    Response ResponsePayload `json:"response"`
    Version  string          `json:"version"`
}

type ResponsePayload struct {
    Text string `json:"text"`
}