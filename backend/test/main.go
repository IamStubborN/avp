package main

import (
	"fmt"
	"log"
	"time"

	serial "github.com/tarm/goserial"
)

const (
	CheckProduct = "*idn?"
	CheckVersion = "system:version?"
	CheckError   = "system:error?"

	Clear = "*cls"

	GetUpperLimit = "calculate:limit:upper?"
	SetUpperLimit = "calculate:limit:upper " // value [1...n]

	GetLowerLimit = "calculate:limit:lower?"
	SetLowerLimit = "calculate:limit:lower " // value [1...n]

	GetReferenceUpperLimit = "sense:range:upper?"
	GetReferenceLowerLimit = "sense:range:lower?"

	GetDigits = "sense:digit?"
	SetDigits = "sense:digit 5" // value [4...6, minimum, maximum]

	// 1 - current pressure
	// 2 - internal current pressure ? probably like 1
	// 3 - external current pressure ? probably like 1
	// 4 - plus pressure from in
	// 5 - minus pressure from in
	// 6 - atmosphere pressure (in HPA)
	GetMeasurePressure = "measure:pressure1?"

	GetOutputStable = "output:stable?"

	GetPressurePoint = "pressure?"
	SetPressurePoint = "pressure " // value [1...n]

	GetPressureSpeed = "pressure:slew?"
	SetPressureSpeed = "pressure:slew " // value ??

	GetPressureMode = "sense:mode?"
	SetPressureMode = "mode: " // value [absolute, gauge]

	GetTurnLimit = "calculate:limit:state?"
	SetTurnLimit = "calculate:limit:state " // value [on, off]

	GetUnit = "unit?"
	SetUnit = "unit " // value [unit_id]
)

func main() {
	cfg := &serial.Config{
		Name:        "/dev/cu.usbserial-143130",
		Baud:        9600,
		ReadTimeout: 500 * time.Millisecond,
	}

	port, err := serial.OpenPort(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer port.Close()

	payload := []byte(SetTurnLimit + "off" + "\n")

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

	// EK-04-USB

	// for {
	// 	b := make([]byte, 5)
	// 	// Reads up to 100 bytes
	// 	_, err = port.Read(b)
	// 	if err != nil {
	// 		fmt.Println(err)
	// 	}
	//
	// 	res := struct {
	// 		Temp int32
	// 	}{}
	//
	// 	fmt.Printf("%X", b)
	//
	// 	if err := binary.Read(bytes.NewBuffer(b), binary.LittleEndian, &res); err != nil {
	// 		log.Fatal(err)
	// 	}
	//
	// 	fmt.Printf("%+v\n", res)
	// }
}
