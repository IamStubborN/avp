package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"time"

	serial "github.com/tarm/goserial"
)

func main() {
	cfg := &serial.Config{
		Name:        "/dev/cu.usbserial-FT3PJJ8Y0",
		Baud:        9600,
		ReadTimeout: 300 * time.Millisecond,
	}

	port, err := serial.OpenPort(cfg)
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		input := scanner.Text()
		data, err := hex.DecodeString(input)
		if err != nil {
			log.Fatal(err)
		}

		if _, err := port.Write(data); err != nil {
			log.Fatal(err)
		}

		b := make([]byte, 30)
		// Reads up to 100 bytes
		_, err = port.Read(b)
		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(hex.EncodeToString(b))
	}

	if scanner.Err() != nil {
		log.Fatal(err)
	}
}
