package main

import(
	//"fmt"
	"errors"
)

var ticketAlreadyUsed = errors.New("Ticked Already Scanned")

type WrongGateError struct{
	TicketType string
	CorrectGate string
}

func (w WrongGateError) Error() string{
	return "salah ruangan cok"
}

func scanTicked (isUsed bool, ticketType string, gate string) error{
	if isUsed == true{
		return ticketAlreadyUsed
	}

	if ticketType != "VIP" || gate != "1"{
		return WrongGateError{
			TicketType: "VIP",
			CorrectGate: "1",
		}
	}
	return nil
}

func usedTicket(isUsed bool) error{
	isUsed = true
	if isUsed{
		return ticketAlreadyUsed
	}
	return nil
}

func main() {

	err := scanTicked(true, "VIP", "1")

	var wrongGate WrongGateError
	if errors.Is(err, ticketAlreadyUsed){
		fmt.Println("dah digunain ge")
	} else if errors.As(err, &wrongGate) { 
		fmt.Printf("salah jir %v, gate nya %v", wrongGate.TicketType, wrongGate.CorrectGate) }
	}
