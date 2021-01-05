package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"time"

	"github.com/tarm/serial"
)

func main() {
	cfg := &serial.Config{
		Name:        "/dev/cu.usbserial-A50285BI",
		Baud:        19200,
		Parity:      serial.ParityNone,
		ReadTimeout: 20 * time.Millisecond,
	}

	port, err := serial.OpenPort(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer port.Close()

	reader := bufio.NewReader(port)
	for {
		line, _, err := reader.ReadLine()
		if err != nil {
			if err == io.EOF {
				continue
			}
			log.Fatal(err)
		}

		res := struct {
			Accept  [2]byte
			Device1 uint16
			Device2 uint16
			Device3 uint16
			Device4 uint16
		}{}

		if err := binary.Read(bytes.NewBuffer(line), binary.BigEndian, &res); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("%x\n", line)        // Println will add back the final '\n'
		fmt.Printf("%v\n", res.Device1) // Println will add back the final '\n'
	}

	// for {
	// 	b := make([]byte, 10)
	// 	// Reads up to 100 bytes
	// 	_, err = port.Read(b)
	// 	if err != nil {
	// 		if err == io.EOF {
	// 			continue
	// 		}
	//
	// 		fmt.Println(err)
	// 	}
	//
	// 	res := struct {
	// 		Accept  [2]byte
	// 		Device1 uint16
	// 		Device2 uint16
	// 		Device3 uint16
	// 		Device4 uint16
	// 	}{}
	//
	// 	if err := binary.Read(bytes.NewBuffer(b), binary.BigEndian, &res); err != nil {
	// 		log.Fatal(err)
	// 	}
	//
	// 	if res.Accept != [2]byte{0xFF, 0xFF} {
	// 		continue
	// 	}
	//
	// 	fmt.Printf("%x\n", b)
	//
	// 	measure := (float64(res.Device1)) / 1000
	// 	pressure := ((measure-4)/(20-4))*(16-0) + 0
	//
	// 	if pressure < 0 {
	// 		continue
	// 	}
	//
	// 	fmt.Println("current: " + strconv.FormatFloat(measure, 'f', 5, 64))
	// 	fmt.Println("pressure: " + strconv.FormatFloat(pressure, 'f', 5, 64))
	// 	fmt.Println("-----------------")
	// }
}
