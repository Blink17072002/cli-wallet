package main

import (
	"errors"
	"fmt"
)

type user struct {
	name     string
	age      int
	location string
}

type transaction struct {
	subject string
	amount  float64
	kind    string
}

type account struct {
	owner       user
	number      string
	balance     float64
	accountType string
	history     []transaction
}

func (acc *account) Deposit(amount float64, subject string) error {
	if len(acc.number) != 10 || acc.owner.name == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return errMessage
	}

	if amount <= 0 {
		errMessage := errors.New("Deposit must be greater than zero.")
		return errMessage
	}

	newTransaction := transaction{
		subject: subject,
		amount:  amount,
		kind:    "credit",
	}

	acc.balance += amount
	acc.history = append(acc.history, newTransaction)

	return nil
}

func (acc *account) Withdraw(amount float64, subject string) error {
	if len(acc.number) != 10 || acc.owner.name == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return errMessage
	}

	if amount > acc.balance {
		errMessage := errors.New("Insufficient funds! Cannot withdraw.")
		return errMessage
	}

	if amount <= 0 {
		errMessage := errors.New("Withdrawal amount must be greater than zero.")
		return errMessage
	}

	newTransaction := transaction{
		subject: subject,
		amount:  amount,
		kind:    "debit",
	}

	acc.balance -= amount
	acc.history = append(acc.history, newTransaction)

	return nil
}

func (senderAcc *account) Transfer(
	receiverAcc *account,
	amount float64, subject string) error {
	if senderAcc.number == receiverAcc.number { // only check for number, not name - two accounts can have the same name but not the same number
		errMessage := errors.New("Invalid transaction! Sender and receiver must be separate entities")
		return errMessage
	}

	err := senderAcc.Withdraw(amount, subject)
	if err != nil {
		return err
	}

	err = receiverAcc.Deposit(amount, subject)
	if err != nil {
		return err
	}
	return nil
}

func (acc *account) CheckBalance() (balance float64, err error) {
	if len(acc.number) != 10 || acc.owner.name == "" {
		errMessage := errors.New("Invalid account number or name! Please try again.")
		return 0, errMessage
	}
	return acc.balance, nil
}

func (acc *account) DisplayTransactionHistory() (history []transaction, err error) {
	if len(acc.number) != 10 || acc.owner.name == "" {
		return nil, errors.New("Invalid account number! Try again.")
	}
	return acc.history, nil
}

func main() {
	joshua := user{
		name:     "Joshua Adeyemo",
		age:      24,
		location: "Lagos, Nigeria",
	}

	joshuaAccount := account{
		owner:       joshua,
		number:      "2116359515",
		balance:     50000.00,
		accountType: "Savings",
		history:     []transaction{},
	}

	joseph := user{
		name:     "Joseph Olaniyi",
		age:      30,
		location: "Osun, Nigeria",
	}

	josephAccount := account{
		owner:       joseph,
		number:      "2233459070",
		balance:     30000.00,
		accountType: "Savings",
		history:     []transaction{},
	}

	err := joshuaAccount.Transfer(&josephAccount, 60000.00, "School Fees")

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(joshuaAccount.CheckBalance())
	fmt.Println(josephAccount.CheckBalance())

	fmt.Println(josephAccount.DisplayTransactionHistory())
	fmt.Println(joshuaAccount.DisplayTransactionHistory())

	fmt.Println(joshuaAccount)
	fmt.Println(josephAccount)
}
