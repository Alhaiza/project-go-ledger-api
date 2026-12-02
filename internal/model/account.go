package model

import "fmt"

type Account struct {
	ID	string
	Balance	int64
	History []string // slice: daftar mutasi bertipe string
}

// Pointer receiver (*Account) mengubah Balance dan History pada struct aslinya
func (a *Account) Credit(amount int64) bool  {
	if amount <= 0 {
		return  false
	}
	a.Balance += amount
	a.History = append(a.History, fmt.Sprintf("CREDIT +%d (balance: %d)", amount, a.Balance))
	return true
}

func (a *Account) Debit(amount int64) bool {
	if amount <= 0 || a.Balance < amount {
		return  false
	}
	a.Balance -= amount
	a.History = append(a.History, fmt.Sprintf("DEBIT -%d (balance: %d)", amount, a.Balance))
	return  true
}
