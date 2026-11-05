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

type account struct {
	owner       user
	number      string
	balance     float64
	accountType string
	history     map[string]float64
}

func deposit(user user, acc account, amount float64, subject string) (name string, balance float64, err error) {
	userName := user.name
	accountNumber := acc.number
	depositAmount := amount
	currentBalance := acc.balance

	if len(accountNumber) != 10 || userName == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return "", 0, errMessage
	}

	if depositAmount <= 0 {
		errMessage := errors.New("Deposit must be greater than zero.")
		return "", 0, errMessage
	}

	currentBalance += depositAmount
	acc.history[subject+"(credit)"] = depositAmount

	return userName, currentBalance, nil
}

func withdraw(user user, acc account, amount float64, subject string) (name string, balance float64, err error) {
	userName := user.name
	accountNumber := acc.number
	currentBalance := acc.balance
	withdrawalAmount := amount

	if len(accountNumber) != 10 || userName == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return "", 0, errMessage
	}

	if currentBalance <= withdrawalAmount {
		errMessage := errors.New("Insufficient funds! Cannot withdraw.")
		return "", 0, errMessage
	}

	currentBalance -= withdrawalAmount
	acc.history[subject+"(debit)"] = withdrawalAmount

	return userName, currentBalance, nil
}

func transfer(
	sender user, senderAcc account,
	receiver user, receiverAcc account,
	amount float64, subject string,
) (senderNewBal float64, receiverNewBal float64, msg string, err error) {
	senderName := sender.name
	senderAccount := senderAcc.number
	senderBalance := senderAcc.balance

	receiverName := receiver.name
	receiverAccount := receiverAcc.number
	receiverBalance := receiverAcc.balance

	transferAmount := amount
	title := subject

	if senderName == receiverName || senderAccount == receiverAccount {
		errMessage := errors.New("Invalid transaction! Sender and receiver must be separate entities")
		return 0, 0, "", errMessage
	}

	if len(senderAccount) != 10 || len(receiverAccount) != 10 {
		errMessage := errors.New("Invalid account number! Try again.")
		return 0, 0, "", errMessage
	}

	if senderBalance <= receiverBalance {
		errMessage := errors.New("Insufficient funds! Cannot transfer.")
		return 0, 0, "", errMessage
	}

	if transferAmount <= 0 {
		errMessage := errors.New("Transfer amount must be greater than zero.")
		return 0, 0, "", errMessage
	}

	withdraw(sender, senderAcc, transferAmount, title)
	deposit(receiver, receiverAcc, transferAmount, title)

	message := "Transfer successful! Congratulations."
	return senderBalance, receiverBalance, message, nil
}

func checkBalance(user user, account account) (balance float64, err error) {
	userName := user.name
	accountNumber := account.number

	if len(accountNumber) != 10 || userName == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return 0, errMessage
	}

	accountBalance := account.balance
	return accountBalance, nil
}

func displayTransactionHistory(user user, account account) (history map[string]float64, err error) {
	userName := user.name
	accountNumber := account.number

	if len(accountNumber) != 10 || userName == "" {
		errMessage := errors.New("Invalid account number! Try again.")
		return nil, errMessage
	}

	transactionHistory := account.history
	return transactionHistory, nil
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
		history:     map[string]float64{},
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
		history:     map[string]float64{},
	}

	transfer(
		joshua,
		joshuaAccount,
		joseph,
		josephAccount,
		5000.00,
		"School Fees",
	)

	fmt.Println(checkBalance(joshua, joshuaAccount))
	fmt.Println(checkBalance(joseph, josephAccount))
	fmt.Println(joshuaAccount)
	fmt.Println(josephAccount)
}
