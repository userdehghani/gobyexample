package main

import "time"

type Transaction struct {
	UserID      string
	Amount      float64
	Timestamp   time.Time
	Legit       bool
	Description string
}

type TransactionHistory struct {
	UserID       string
	Transactions []Transaction
}

func main() {}
