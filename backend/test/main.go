package main

import (
	"fmt"
	"log"
	"time"

	serial "github.com/tarm/goserial"
)

func main() {
	cfg := &serial.Config{
		Name:        "/dev/cu.usbserial-143130",
		Baud:        9600,
		ReadTimeout: 1000 * time.Millisecond,
	}

	port, err := serial.OpenPort(cfg)
	if err != nil {
		log.Fatal(err)
	}
	// SYSTem:VERSion?

	payload := []byte("system:error?\n")
	// payload := []byte("pressure 0\n")

	if _, err := port.Write(payload); err != nil {
		log.Fatal(err)
	}

	b := make([]byte, 50)
	// Reads up to 100 bytes
	_, err = port.Read(b)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(b))
}
