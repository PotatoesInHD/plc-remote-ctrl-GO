package httpx

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func RespondWithError(w http.ResponseWriter, code int, msg string) {
	// after creating error struct respond with json
	/* 	type errorRespond struct {
	   		Error string `json:"error"`
	   	}
	   	respBody := errorRespond{Error: msg} */
	log.Println("responded with error", msg)
	RespondWithTwiML(w, code, msg)
}

func RespondWithJSON(w http.ResponseWriter, code int, payload any) {
	respBody := payload
	// marshal struct into []bytes to be sent as json
	res, err := json.Marshal(respBody)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "Something went wrong"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(res)
}

func RespondWithTwiML(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(code)
	responseMsg := "<Response></Response>"
	if msg != "" {
		responseMsg = fmt.Sprintf("<Response><Message>%s</Message></Response>", msg)
	}
	log.Println("responded with twiml: ", responseMsg)
	w.Write([]byte(responseMsg))
}
