package main

import (
	"encoding/json"
	"fmt"
)

type MenuItem struct{
	Code string
	Name string
	Price int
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

func (o Order) total() int {
	total := 0
	for i:=0; i<len(o.Item); i++{
		total += o.Item[i].Price
		}
	return total
}

func (o *Order) checkout() {
	//calculate := 0
	if o.Paid{
		return
	}

	o.Paid = true
	pointsBonus := 10
	
	if o.Customer != nil{
		o.Customer.Points += len(o.Item)*pointsBonus 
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
a.checkout()
fmt.Println("Points : ", a.Customer.Points)


rawJSON, err := json.Marshal(a)
if err != nil {
	fmt.Println("Json Error : ", err)
	return
}

fmt.Println(string(rawJSON))
}
