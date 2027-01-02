package main

import (
	//"github.com/aws/aws-sdk-go-v2/config"
	//"github.com/aws/aws-sdk-go-v2/service/s3"
	"fmt"
	"log"
	"net/http"

	"github.com/PotatoesInHD/plc-remote-ctrl-GO/internal/api"
	"github.com/PotatoesInHD/plc-remote-ctrl-GO/internal/plc"
)

type Server struct {
	ServeMux http.Handler
	Addr     string
}

func main() {
	// setup config file
	apiCfg := api.ApiConfigSetup()
	// create channel and start plc communication
	apiCfg.WebHookCh = make(chan api.WebHookRequest)
	go plc.Run(apiCfg)

	// multiplexer that routes http stuff to different handlers
	mux := http.NewServeMux()
	// configure server
	s := Server{ServeMux: mux, Addr: apiCfg.ServerPort}
	// configure api handlers and patterns
	mux.HandleFunc("POST /"+apiCfg.TwilioWebHookURL, apiCfg.HandlerWebHook)
	// starts server
	fmt.Println("Starting Server on Port", apiCfg.ServerPort)
	log.Fatal(http.ListenAndServe(s.Addr, s.ServeMux))
}
