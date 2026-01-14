package main

import (
	"booking-app/utils"
	"fmt"
	"sync"
	"time"
)

const conferenceName string = "Go Conference"

var wg = sync.WaitGroup{}

func main() {
	const conferenceTickets uint = 50
	var remainingTickets uint = conferenceTickets
	var bookings []utils.UserData

	greetUsers(conferenceTickets, remainingTickets)

	for {
		firstName, lastName, userEmail, userTickets := utils.GetUserInputs()
		isValidName, isValidEmail, isValidTicketNumber := utils.ValidateUserInput(firstName, lastName, userEmail, userTickets, remainingTickets)

		if isValidName && isValidEmail && isValidTicketNumber {
			utils.BookTickets(&bookings, &remainingTickets, userTickets, firstName, lastName, userEmail)
			wg.Add(1)
			go sendTicket(userTickets, firstName, lastName, userEmail)
		} else {
			fmt.Println("--- ERROR ---")
			if !isValidTicketNumber {
				fmt.Printf("You cannot book %v tickets. Only %v tickets remain.\n", userTickets, remainingTickets)
			}
			if !isValidName {
				fmt.Println("Your first name and last name must contain at least 2 characters.")
			}
			if !isValidEmail {
				fmt.Println("Your email address must contain @ sign.")
			}
			fmt.Println("-------------")
			continue
		}

		fmt.Printf("%v tickets remaining for %v\n", remainingTickets, conferenceName)
		if remainingTickets == 0 {
			// end program
			fmt.Println("\nOur conference is booked out. Come back next year.")
			break
		}
	}
	utils.PrintBookings(bookings)
	wg.Wait()
}

func greetUsers(conferenceTickets, remainingTickets uint) {
	fmt.Printf("Welcome to our %s booking application.\n", conferenceName)
	fmt.Println("We have total of", conferenceTickets, "tickets and", remainingTickets, "are still available.")
	fmt.Println("Get your tickets here to attend.")
}

func sendTicket(userTickets uint, firstName, lastName, email string) {
	var ticket = fmt.Sprintf("%v tickets for %v %v", userTickets, firstName, lastName)
	time.Sleep(10 * time.Second)
	fmt.Println("\n--------------------------")
	fmt.Printf("Sending ticket:\n\t%v \nto email address:\n\t%v\n", ticket, email)
	fmt.Printf("--------------------------\n\n")
	wg.Done()
}
