package main

import "fmt"

/**
* structs, nested structs, methods on structs and struct embedding
 */

type MessageToSend struct {
	phoneNumber int
	message     string
	sender User
	recipient User
}

type User struct {
	name string
	age int
	number int
}

type Admin struct {
	User
	level string
}


type authenticationStruct struct {
	username string
	password string
}

func (authI authenticationStruct) getBasicAuth() string {
	return fmt.Sprintf("Authentication: Basic %s: %s", authI.username, authI.password)
}

func testAuth(authInfo authenticationStruct) {
	fmt.Println(authInfo.getBasicAuth())
}

func SendMessage(sms MessageToSend) {
	fmt.Printf("Sending message: %s to %v\n", sms.message, sms.phoneNumber)
}

/**
* interfaces with methods and structs implementing interfaces
*/

type employee interface {
	getName() string
	getSalary() int
}

type contractor struct {
	name string
	hourlyPay int
	hoursPerYear int
}

func (c contractor) getName() string {
	return c.name
}

func (c contractor) getSalary() int {
	return c.hourlyPay * c.hoursPerYear 
}

func printEmployeeInfo(e employee) {
	fmt.Println(e.getName(), "earns", e.getSalary())
}

/*
* incrementSends takes the number of sends so far and the number of sends to add
* and returns the new total number of sends
 */
func incrementSends(sendsSofar, sendsToAdd int) int {
	return sendsSofar + sendsToAdd
}

/*
* type assertions
*/

type expense interface {
	cost() string
}

type email struct {
	body string
	toAddress string
}


func (e email) cost() float64 {
	return float64(len(e.body)) * 0.1
}

func getExpenseReport(e expense) (string, float64) {
	em, ok := e.(email)
	
	if(ok){
		return em.toAddress, em.cost()
	}

	return "", 0.0
}

/*
* switch with type assertions
*/

func getReport(e expense) (string, float64) {
	switch v := e.(type) {
	    case email:
		    return v.toAddress, v.cost()
		default: 
		   return "", 0.0
	}
}

func getNames() (string, string) {
	return "John", "Doe"
}

func yearsUntilEvents(age int) (yearsUntilAdult int, yearsUntilDrinking int, yearsUntilCarRental int) {
	yearsUntilAdult = 18 - age

	if yearsUntilAdult < 0 {
		yearsUntilAdult = 0
	}

	yearsUntilDrinking = 21 - age
	if yearsUntilDrinking < 0 {
		yearsUntilDrinking = 0
	}

	yearsUntilCarRental = 25 - age
	if yearsUntilCarRental < 0 {
		yearsUntilCarRental = 0
	}

	return yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental
}

func test(age int) {
	fmt.Println("Age :", age)
	yearsUntilAdult, yearsUntilDrinking, yearsUntilCarRental := yearsUntilEvents(age)
	fmt.Println("Years until adult:", yearsUntilAdult)
	fmt.Println("Years until drinking:", yearsUntilDrinking)
	fmt.Println("Years until car rental:", yearsUntilCarRental)
}

func main() {
	//fmt.Println("hello there")
	sendsSofar := 430

	const sendsToAdd = 25

	sendsSofar = incrementSends(sendsSofar, sendsToAdd)

	fmt.Println("you've sent", sendsSofar, "messages")

	fmt.Println("=========================")

	firstName, _ := getNames()

	fmt.Println("welcome to Textio", firstName)

	fmt.Println("=========================")

	test(24)

	fmt.Println("=========================")

	SendMessage(MessageToSend{phoneNumber: 1234567890, message: "Hello, World!"})

	fmt.Println("=========================")
	
	authInfo := authenticationStruct{username: "myUsername", password: "myPassword"}
	testAuth(authInfo)

	fmt.Println("=========================")
	
	contractor1 := contractor{name: "Jane Smith", hourlyPay: 50, hoursPerYear: 2000}
	printEmployeeInfo(contractor1)
}
