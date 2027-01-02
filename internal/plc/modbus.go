package plc

import (
	"fmt"

	"github.com/PotatoesInHD/plc-remote-ctrl-GO/internal/api"
)

func Run(a *api.Config) {
	fmt.Println("Top of PLC Run")

	for {
		whRequest := api.WebHookRequest{}
		select {
		case whRequest = <-a.WebHookCh:
			fmt.Println(whRequest)
		default:
			continue
		}
	}
}
