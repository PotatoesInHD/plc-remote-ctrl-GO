package api

import (
	"io"
	"log"
	"net/http"
	"net/url"

	"github.com/PotatoesInHD/plc-remote-ctrl-GO/internal/httpx"
	twilioClient "github.com/twilio/twilio-go/client"
)

const maxBytes = 1 << 20

type WebHookRequest struct {
	Body string
	From string
}

func (a *Config) HandlerWebHook(w http.ResponseWriter, r *http.Request) {
	signature := r.Header.Get("X-Twilio-Signature")
	reqBody := http.MaxBytesReader(w, r.Body, maxBytes)
	reqBodyBytes, err := io.ReadAll(reqBody)
	if err != nil {
		httpx.RespondWithError(w, http.StatusRequestEntityTooLarge, "Error: Request body too large")
		return
	}
	fullURL := "https" + "://" + r.Host + r.URL.RequestURI()
	reqValidator := twilioClient.NewRequestValidator(a.TwilioAuthToken)
	valid := reqValidator.ValidateBody(fullURL, reqBodyBytes, signature)
	if !valid {
		httpx.RespondWithError(w, http.StatusUnauthorized, "Error: You are not authorized")
		return
	}
	httpx.RespondWithTwiML(w, http.StatusOK, "")

	values, err := url.ParseQuery(string(reqBodyBytes))
	if err != nil {
		log.Printf("%v", err)
		return
	}
	a.WebHookCh <- WebHookRequest{From: values.Get("From"), Body: values.Get("Body")}
}
