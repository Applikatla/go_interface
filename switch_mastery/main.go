package main

import (
	"fmt"
)

type Payment interface {
	Pay() string
}

type CreditCard struct {
	CardNumber string
}

type UPI struct {
	UPIId string
}

type Cash struct {
	Amount string
}

func ProcessPayment(p Payment) {
	switch v := p.(type) {
	case CreditCard:
		{
			_ = v
			fmt.Println("credit card case..........")
			fmt.Println(v.Pay())
		}
	case UPI:
		{
			fmt.Println("upi case...............")
			fmt.Println(v.Pay())
		}
	case Cash:
		{
			fmt.Println("cash case...............")
			fmt.Println(v.Pay())
		}
	}
}

func (c CreditCard) Pay() string {
	return c.CardNumber
}

func (u UPI) Pay() string {
	return u.UPIId
}

func (ca Cash) Pay() string {
	return ca.Amount
}

func main() {
	c := CreditCard{
		CardNumber: "1234",
	}
	ProcessPayment(c)
	upi := UPI{
		UPIId: "upi@123",
	}
	ProcessPayment(upi)
	cash := Cash{
		Amount: "50000$",
	}

	ProcessPayment(cash)
}
