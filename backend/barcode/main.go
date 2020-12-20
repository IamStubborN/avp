package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"time"

	"github.com/tarm/serial"
)

func main() {
	cfg := &serial.Config{
		Name:        "/dev/cu.usbserial-144130",
		Baud:        19200,
		Parity:      serial.ParityNone,
		StopBits:    serial.Stop1,
		ReadTimeout: 1500 * time.Millisecond,
	}

	port, err := serial.OpenPort(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer port.Close()

	data, err := ioutil.ReadFile("test.txt")
	if err != nil {
		log.Fatalln(err)
	}

	if _, err := port.Write(data); err != nil {
		log.Println(err)
	}

	buf := make([]byte, 1000)
	if _, err := port.Read(buf); err != nil {
		log.Println(err)
	}

	fmt.Println(string(buf))
}
