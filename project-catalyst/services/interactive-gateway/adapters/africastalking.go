package adapters

import (
	"net/http"
)

type AfricasTalkingAdapter struct{}

func NewAfricasTalkingAdapter() *AfricasTalkingAdapter {
	return &AfricasTalkingAdapter{}
}

func (a *AfricasTalkingAdapter) Name() string {
	return "africastalking"
}

func (a *AfricasTalkingAdapter) Decode(r *http.Request) (*IngressRequest, error) {
	if err := r.ParseForm(); err != nil {
		return nil, err
	}

	// AT format: sessionId, serviceCode, phoneNumber, text
	return &IngressRequest{
		SessionID:   r.FormValue("sessionId"),
		MSISDN:      r.FormValue("phoneNumber"),
		ServiceCode: r.FormValue("serviceCode"),
		Input:       r.FormValue("text"),
	}, nil
}

func (a *AfricasTalkingAdapter) Encode(w http.ResponseWriter, resp *IngressResponse) error {
	w.Header().Set("Content-Type", "text/plain")
	
	prefix := "CON "
	if resp.Action == "END" {
		prefix = "END "
	}
	
	_, err := w.Write([]byte(prefix + resp.Message))
	return err
}
