package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"strconv"
	"time"

	"github.com/tarm/serial"
)

func main() {
	cfg := &serial.Config{
		Name:        "/dev/cu.usbserial-142130",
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
	// for {
	// 	time.Sleep(time.Millisecond * 100)
	// 	b, err := ioutil.ReadAll(reader)
	// 	if err != nil {
	// 		if err == io.EOF {
	// 			fmt.Println(err)
	// 			continue
	// 		}
	//
	// 		log.Fatal(err)
	// 	}
	//
	// 	fmt.Println(string(b))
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
	// 		// log.Fatal(err)
	// 	}
	//
	// 	fmt.Printf("%x\n", b)           // Println will add back the final '\n'
	// 	fmt.Printf("%v\n", res.Device1) // Println will add back the final '\n'
	// }

	// time.Sleep(time.Second)
	//
	for {
		arr := make([]byte, 0, 10)

		for {
			b, err := reader.ReadByte()
			if err != nil {
				if err == io.EOF {
					fmt.Println(err)
					continue
				}

				fmt.Println(err)
			}

			arr = append(arr, b)

			if len(arr) == 10 {
				break
			}
		}

		res := struct {
			Accept  [2]byte
			Device1 uint16
			Device2 uint16
			Device3 uint16
			Device4 uint16
		}{}

		if err := binary.Read(bytes.NewBuffer(arr), binary.BigEndian, &res); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("%x\n", arr)

		if res.Accept != [2]byte{0xFF, 0xFF} {
			fmt.Println(res.Accept != [2]byte{0xFF, 0xFF})
			continue
		}

		measure := (float64(res.Device1)) / 1000
		pressure := ((measure-4)/(20-4))*(16-0) + 0

		if pressure < 0 {
			log.Println(pressure < 0)
			continue
		}

		fmt.Println("current: " + strconv.FormatFloat(measure, 'f', 5, 64))
		fmt.Println("pressure: " + strconv.FormatFloat(pressure, 'f', 5, 64))
		fmt.Println("-----------------")
	}
}
