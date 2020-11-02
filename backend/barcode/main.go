package main

import (
	"log"
	"net"
)

func main() {
	socket, err := net.Dial("tcp", "192.168.1.87:9100")
	if err != nil {
		log.Fatal(err)
	}
	defer socket.Close()

	payload := `SIZE 90 mm,60 mm
GAP 3 mm,0 mm
REFERENCE 0,0
SPEED 5.0
DENSITY 8
SET PEEL OFF
SET CUTTER OFF
SET PARTIAL_CUTTER OFF
SET TEAR ON
DIRECTION 0
SHIFT 0
OFFSET 0 mm
CLS
TEXT 100,100,"5",0,1,1,"\["]DEMO FOR TEXT\["]"
TEXT 100,200,"ROMAN.TTF",0,1,20,"\["]True Type Font Test Print\["]"
QRCODE 10,10,H,4,A,0,"ABCabc123"
QRCODE 160,160,H,4,A,0,"123ABCabc"
QRCODE 310,310,H,4,A,0,"打印机ABCabc123"
PRINT 1,1
`

	socket.Write([]byte(payload))
}
