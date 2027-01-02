package api

import (
	"github.com/joho/godotenv"
	"os"
)

type Config struct {
	PlcIP            string
	ServerPort       string
	TwilioAPIKey     string
	TwilioAPISID     string
	TwilioAuthToken  string
	TwilioToNumber   string
	TwilioFromNumber string
	TwilioWebHookURL string
	WebHookCh        chan WebHookRequest
}

func ApiConfigSetup() *Config {
	godotenv.Load()
	return &Config{
		PlcIP:            os.Getenv("PLC_IP"),
		ServerPort:       os.Getenv("SERVER_PORT"),
		TwilioAPIKey:     os.Getenv("TWILIO_API_KEY"),
		TwilioAPISID:     os.Getenv("TWILIO_API_SID"),
		TwilioAuthToken:  os.Getenv("TWILIO_AUTH_TOKEN"),
		TwilioToNumber:   os.Getenv("TWILIO_TO_NUMBER"),
		TwilioFromNumber: os.Getenv("TWILIO_FROM_NUMBER"),
		TwilioWebHookURL: os.Getenv("TWILIO_WEBHOOK_ENDPOINT"),
	}
}
