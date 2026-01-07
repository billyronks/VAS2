package adapters

import (
	"encoding/json"
	"net/http"
)

type StandardJSONAdapter struct{}

func NewStandardJSONAdapter() *StandardJSONAdapter {
	return &StandardJSONAdapter{}
}

func (a *StandardJSONAdapter) Name() string {
	return "standard"
}

func (a *StandardJSONAdapter) Decode(r *http.Request) (*IngressRequest, error) {
	var req IngressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, err
	}
	return &req, nil
}

func (a *StandardJSONAdapter) Encode(w http.ResponseWriter, resp *IngressResponse) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(resp)
}
