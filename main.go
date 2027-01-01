package main

import (
	//"github.com/aws/aws-sdk-go-v2/config"
	//"github.com/aws/aws-sdk-go-v2/service/s3"
	"log"
	"net/http"

	"github.com/PotatoesInHD/plc-remote-ctrl-GO/internal/api"
)

type Server struct {
	ServeMux http.Handler
	Addr     string
}

func main() {
	// need to start a go routine here that starts up plc modbus stuff
	// unless we dont need to constantly read plc. then can have handler
	// call the plc funcs and read or write whatever it needs to then wait for next hook.

	// setup config file
	apiCfg := api.ApiConfigSetup()

	// multiplexer that routes http stuff to different handlers
	mux := http.NewServeMux()
	// configure server
	s := Server{ServeMux: mux, Addr: apiCfg.ServerPort}
	// configure api handlers and patterns
	mux.HandleFunc("POST /"+apiCfg.TwilioWebHookURL, apiCfg.HandlerWebHook)
	// starts server
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}
