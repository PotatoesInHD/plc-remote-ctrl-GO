package main

import (
	//"github.com/aws/aws-sdk-go-v2/config"
	//"github.com/aws/aws-sdk-go-v2/service/s3"

	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/PotatoesInHD/plc-remote-ctrl-GO/internal/httpx"
	"github.com/joho/godotenv"
	twilioClient "github.com/twilio/twilio-go/client"
)

const maxBytes = 1 << 20

type apiConfig struct {
	plcIP            string
	serverPort       string
	twilioAPIKey     string
	twilioAPISID     string
	twilioAuthToken  string
	twilioToNumber   string
	twilioFromNumber string
	twilioWebHookURL string
	webhookCh        chan string
}

type Server struct {
	ServeMux http.Handler
	Addr     string
}

func apiConfigSetup() apiConfig {
	godotenv.Load()
	return apiConfig{
		plcIP:            os.Getenv("PLC_IP"),
		serverPort:       os.Getenv("SERVER_PORT"),
		twilioAPIKey:     os.Getenv("TWILIO_API_KEY"),
		twilioAPISID:     os.Getenv("TWILIO_API_SID"),
		twilioAuthToken:  os.Getenv("TWILIO_AUTH_TOKEN"),
		twilioToNumber:   os.Getenv("TWILIO_TO_NUMBER"),
		twilioFromNumber: os.Getenv("TWILIO_FROM_NUMBER"),
		twilioWebHookURL: os.Getenv("TWILIO_WEBHOOK_ENDPOINT"),
	}
}

func main() {
	// need to start a go routine here that starts up plc modbus stuff
	// unless we dont need to constantly read plc. then can have handler
	// call the plc funcs and read or write whatever it needs to then wait for next hook.

	// setup config file
	apiCfg := apiConfigSetup()
	// multiplexer that routes http stuff to different handlers
	mux := http.NewServeMux()
	// configure server
	s := Server{ServeMux: mux, Addr: apiCfg.serverPort}
	// configure api handlers and patterns
	mux.HandleFunc("POST /"+apiCfg.twilioWebHookURL, apiCfg.handlerWebHook)
	mux.HandleFunc("GET /"+apiCfg.twilioWebHookURL, apiCfg.handlerWebHook)
	// starts server
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}

func (a *apiConfig) handlerWebHook(w http.ResponseWriter, r *http.Request) {
	signature := r.Header.Get("X-Twilio-Signature")
	fmt.Println(signature)
	reqBody := http.MaxBytesReader(w, r.Body, maxBytes)
	reqBodyBytes, err := io.ReadAll(reqBody)
	if err != nil {
		httpx.RespondWithError(w, http.StatusRequestEntityTooLarge, "Error: Request body too large")
		return
	}
	fullURL := "https" + "://" + r.Host + r.URL.RequestURI()
	reqValidator := twilioClient.NewRequestValidator(a.twilioAuthToken)
	valid := reqValidator.ValidateBody(fullURL, reqBodyBytes, signature)
	if !valid {
		httpx.RespondWithError(w, http.StatusUnauthorized, "Error: You are not authorized")
		return
	}
	httpx.RespondWithTwiML(w, http.StatusOK, "")
	return
}
