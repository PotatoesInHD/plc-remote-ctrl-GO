package plc

import (
	"fmt"
	"github.com/PotatoesInHD/plc-remote-ctrl-GO/internal/api"
	"github.com/simonvetter/modbus"
	"log"
	"time"
)

func Run(a *api.Config) {
	var client *modbus.ModbusClient
	// for a TCP endpoint
	// (see examples/tls_client.go for TLS usage and options)
	client, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:     fmt.Sprintf("tcp://%s:502", a.PlcIP),
		Timeout: 1 * time.Second,
	})
	if err != nil {
		log.Fatal("failed to create modbus client")
	}
	// now that the client is created and configured, attempt to connect
	err = client.Open()
	if err != nil {
		log.Fatal("failed to connect to plc")
		// error out if we failed to connect/open the device
		// note: multiple Open() attempts can be made on the same client until
		// the connection succeeds (i.e. err == nil), calling the constructor again
		// is unnecessary.
		// likewise, a client can be opened and closed as many times as needed.
	}
	fmt.Println("Modbus PLC Connection Succeeded. PLC IP:", a.PlcIP)

	for {
		whRequest := api.WebHookRequest{}
		select {
		case whRequest = <-a.WebHookCh:
			writeToPLC(whRequest.Body, client)
			continue
		default:
			time.Sleep(3 * time.Second)
			continue
		}

		// read a single 16-bit holding register
		var reg16 uint16
		reg16, err = client.ReadRegister(0x0000, modbus.HOLDING_REGISTER)
		if err != nil {
			fmt.Println("reading register:", err)
		} else {
			// use value
			fmt.Printf("value: %v\n", reg16)        // as unsigned integer
			fmt.Printf("value: %v\n", int16(reg16)) // as signed intege
		}

		/* 	// read text registers from plc
		   	var textBytes []byte
		   	textBytes, err = client.ReadBytes(0x9000, 6, modbus.RegType(0))
		   	if err != nil {
		   		fmt.Println("reading register:", err)
		   	} else {
		   		// flips bytes in place. little endian regType not working for some reason.
		   		for i := 0; i+1 < len(textBytes); i += 2 {
		   			textBytes[i], textBytes[i+1] = textBytes[i+1], textBytes[i]
		   		}
		   		fmt.Printf("value: %v\n", string(textBytes))
		   	} */

		var regBool bool
		regBool, err = client.ReadCoil(0x2000)
		if err != nil {
			fmt.Println("reading coil:", err)
		} else {
			fmt.Printf("value: %v\n", regBool)
		}

		err = client.WriteCoil(0x2002, true)
		if err != nil {
			fmt.Println("writing coil:", err)
		}

		client.Close()
	}
}

func writeToPLC(body string, client *modbus.ModbusClient) {
	// write to text registers in plc
	bodyBytes := []byte(body)
	//if odd add a null on the end before flipping bytes so letters line up properly in plc.
	if len(bodyBytes)%2 != 0 {
		bodyBytes = append(bodyBytes, byte(0))
	}
	for i := 0; i+1 < len(bodyBytes); i += 2 {
		bodyBytes[i], bodyBytes[i+1] = bodyBytes[i+1], bodyBytes[i]
	}
	err := client.WriteRawBytes(0x9000, bodyBytes)
	if err != nil {
		fmt.Println("reading register:", err)
	} else {
		fmt.Printf("value: %v\n", string(bodyBytes))
	}
}
