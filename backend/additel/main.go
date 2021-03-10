package main

import (
	"fmt"
	"log"
	"time"

	"github.com/tarm/serial"
)

const (
	CheckProduct = "*idn?"           // '822190C0003',MPC-HOST 1.1.4.1
	CheckVersion = "system:version?" // 1999.0
	CheckError   = "system:error?"   // 0,"No error"; -110,"Command header error;sense

	Clear = "*rst" // EOF

	GetUpperLimit = "calculate:limit:upper?" // 1,KGF
	SetUpperLimit = "calculate:limit:upper " // EOF; value [1...n]

	GetLowerLimit = "calculate:limit:lower?" // 0,KGF
	SetLowerLimit = "calculate:limit:lower " // EOF; value [1...n]

	GetReferenceUpperLimit = "sense:range:upper?" // 20.39432,KGF
	GetReferenceLowerLimit = "sense:range:lower?" // 0,KGF

	GetDigits = "sense:digit?"  // 5
	SetDigits = "sense:digit 5" // EOF; value [4...6, minimum, maximum]

	// 1 - current pressure; 								0.001784242,KGF
	// 2 - internal current pressure ? probably like 1		0.002130162,KGF
	// 3 - external current pressure ? probably like 1		0.001846238,KGF
	// 4 - plus pressure from in							1.385815,KGF
	// 5 - minus pressure from in							0.006697106,KGF
	// 6 - atmosphere pressure (in HPA)						990.6201,HPA
	GetMeasurePressure = "measure:pressure6?"

	GetOutputStable = "output:stable?" // pressure is stable or not; [0, 1]

	GetPressurePoint = "pressure?"  // current pressure point
	SetPressurePoint = "pressure 0" // EOF; value [1...n]

	GetPressureSpeed = "pressure:slew?" // 10.19716,KGF
	SetPressureSpeed = "pressure:slew " // EOF; value 0.120 KGF - 10.19716 KGF

	GetPressureMode = "sense:mode?" // GAUGE
	SetPressureMode = "mode: "      // EOF; value [absolute, gauge]

	GetTurnLimit = "calculate:limit:state?"
	SetTurnLimit = "calculate:limit:state " // EOF; value [on, off]

	GetUnit = "unit?"   // KGF
	SetUnit = "unit 10" // EOF; value [unit_id]
)

func main() {
	cfg := &serial.Config{
		Name:        "/dev/cu.usbserial-14430",
		Baud:        9600,
		ReadTimeout: 500 * time.Millisecond,
	}

	port, err := serial.OpenPort(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer port.Close()

	payload := []byte(CheckProduct + "\n")

	for i := 0; i < 100; i++ {

		if _, err := port.Write(payload); err != nil {
			log.Fatal(err)
		}

		b := make([]byte, 100)
		// Reads up to 100 bytes
		_, err = port.Read(b)
		if err != nil {
			fmt.Println(err)
		}

		fmt.Println(string(b))

	}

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
