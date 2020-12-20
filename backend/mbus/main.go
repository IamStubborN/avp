package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"time"

	"github.com/goburrow/modbus"
)

func main() {
	// Modbus RTU/ASCII
	handler := modbus.NewRTUClientHandler("/dev/cu.usbserial-143130")
	handler.BaudRate = 9600
	handler.DataBits = 8
	handler.Parity = "N"
	handler.StopBits = 1
	handler.SlaveId = 1
	handler.Timeout = 5 * time.Second

	_ = handler.Connect()
	defer handler.Close()

	client := modbus.NewClient(handler)

	results, err := client.ReadInputRegisters(0, 5)
	if err != nil {
		log.Fatal(err)
	}

	res := struct {
		Temp     int16
		Humidity int16
		Pressure int16
		Freq     int16
		Voltage  int16
	}{}

	if err := binary.Read(bytes.NewBuffer(results), binary.BigEndian, &res); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", res)
}
