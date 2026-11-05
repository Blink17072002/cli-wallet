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

func deposit(acc account, amount float64, subject string) (depositAcc account, err error) {
	if len(acc.number) != 10 || acc.owner.name == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return acc, errMessage
	}

	if amount <= 0 {
		errMessage := errors.New("Deposit must be greater than zero.")
		return acc, errMessage
	}

	newTransaction := transaction{
		subject: subject,
		amount:  amount,
		kind:    "credit",
	}

	acc.balance += amount
	acc.history = append(acc.history, newTransaction)

	return acc, nil
}

func withdraw(acc account, amount float64, subject string) (withdrawalAcc account, err error) {
	if len(acc.number) != 10 || acc.owner.name == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return acc, errMessage
	}

	if amount > acc.balance {
		errMessage := errors.New("Insufficient funds! Cannot withdraw.")
		return acc, errMessage
	}

	if amount <= 0 {
		errMessage := errors.New("Withdrawal amount must be greater than zero.")
		return acc, errMessage
	}

	newTransaction := transaction{
		subject: subject,
		amount:  amount,
		kind:    "debit",
	}

	acc.balance -= amount
	acc.history = append(acc.history, newTransaction)

	return acc, nil
}

func transfer(
	senderAcc account, receiverAcc account,
	amount float64, subject string,
) (senderAccount account, receiverAccount account, err error) {
	title := subject

	if senderAcc.number == receiverAcc.number { // only check for number, not name - two accounts can have the same name but not the same number
		errMessage := errors.New("Invalid transaction! Sender and receiver must be separate entities")
		return senderAcc, receiverAcc, errMessage
	}

	senderAccount, err = withdraw(senderAcc, amount, title)
	if err != nil {
		return senderAcc, receiverAcc, err
	}

	receiverAccount, err = deposit(receiverAcc, amount, title)
	if err != nil {
		return senderAcc, receiverAcc, err
	}

	// message := "Transfer successful! Congratulations."
	return senderAccount, receiverAccount, nil
}

func checkBalance(account account) (balance float64, err error) {
	if len(account.number) != 10 || account.owner.name == "" {
		errMessage := errors.New("Invalid account number or name! Please try again.")
		return 0, errMessage
	}

	return account.balance, nil
}

func displayTransactionHistory(account account) (history []transaction, err error) {
	if len(account.number) != 10 || account.owner.name == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return nil, errMessage
	}

	return account.history, nil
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

	joshuaAccount, josephAccount, err := transfer(joshuaAccount, josephAccount, 5000.00, "School Fees")

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(checkBalance(joshuaAccount))
	fmt.Println(checkBalance(josephAccount))
	fmt.Println(joshuaAccount)
	fmt.Println(josephAccount)
}
