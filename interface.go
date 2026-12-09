package main

import (
	"encoding/json"
	"fmt"
)

type Notifier interface{
	Send(to string, message string) string
}

type PaymentMethod interface{
	Pay(amount int) (string, error)
}

type MenuItem struct{
	Code string
	Name string
	Price int
}

type SMS struct{
	SenderName string
	SenderContact string
}

type WhatsApp struct{
	SenderName string
}

type Customer struct{
	ID string `json:"id"`
	Name string `json:"name"`
	Points int `json:"points"`
	SecretPIN int `json:"-"`
}

type Order struct{
	*Customer
	Item []MenuItem
	Paid bool
}

type Cash struct{
	CashReceived int
}

type Qris struct{
	MerchanID string
}

func (c Cash) Pay(amount int) (string, error){
	if c.CashReceived < amount{
		return "", fmt.Errorf("there is not enough money, need Rp. %d, diterima : Rp. %d", amount, c.CashReceived)

	}else{
		change := c.CashReceived-amount
		return fmt.Sprintf("Thank You for ur Payment, here is ur change: %v", change), nil
	}
}

func (q Qris) Pay(amount int) (string, error){
	return fmt.Sprintf("Your Payment is Succes :%v", q.MerchanID), nil
}


func (o Order) total() int {
	total := 0
	for i:=0; i<len(o.Item); i++{
		total += o.Item[i].Price
		}
	return total
}

func (s SMS) Send(to string, message string) string{
	return fmt.Sprintf("[SMS <%s, %v> -> %s]: %s", s.SenderName, s.SenderContact, to, message)
}

func (w WhatsApp) Send(to string, message string) string{ // (w WhatsApp)  receiver 
	return fmt.Sprintf("[wa <%s> -> %s]: %s", w.SenderName, to, message )
}

func (o *Order) checkout(pm PaymentMethod, n Notifier) {
	//calculate := 0
	if o.Paid{
		return
	} //menyelesaikan proes checkout klo misal udh di proses ga di proses dua kali

	payStatus, err:= pm.Pay(o.total(),)// dikirim dari main, jadi mau qrish atau cash
	if err != nil{
		fmt.Println("uang lu kurang ye:", err)
		return
	}
	fmt.Println(payStatus)

	o.Paid = true
	pointsBonus := 10
	
	if o.Customer != nil{
		o.Customer.Points += len(o.Item)*pointsBonus 
		receipt := n.Send(o.Customer.Name, fmt.Sprintf("order paid Rp %d, Total Points : %d", o.total(), o.Customer.Points) )
		fmt.Println(receipt)
	}
	
}

func NewOrder(cust *Customer, items []MenuItem) Order{
	return Order{
		Customer: cust,
		Item: items,
		Paid: false,
	}
}

func main() {

	//payment := Qris{MerchanID: "Dana"}
	payment1 := Cash{CashReceived: 12000}
	//wa := WhatsApp{SenderName: "Luthfea"}
	sms := SMS{SenderName: "Fea", SenderContact: "12"}

	
	item := MenuItem{
		Code: "LT2",
		Name: "Latte",
		Price: 12000,
	}
	

	item2:= MenuItem{
		Code: "LT2",
		Name: "Latte",
		Price: 10000,
	}
	
	person := Customer{
		Name: "Fayyaza",
		Points: 0,
		ID: "Pelanggan",
		SecretPIN: 123,
	}

a:=NewOrder(&person, []MenuItem{item, item2})
fmt.Println("Rp. ", a.total())
a.checkout(payment1, sms)
fmt.Println("Points : ", a.Customer.Points)


rawJSON, err := json.Marshal(a)
if err != nil {
	fmt.Println("Json Error : ", err)
	return
}

fmt.Println(string(rawJSON))
}


