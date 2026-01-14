package utils

import (
	"fmt"
	"strings"
)

type UserData struct {
	firstName string
	lastName  string
	email     string
	tickets   uint
}

func GetUserInputs() (string, string, string, uint) {
	var firstName, lastName, userEmail string
	var userTickets uint

	fmt.Println("\nEnter your first name:")
	fmt.Scan(&firstName)

	fmt.Println("Enter your last name:")
	fmt.Scan(&lastName)

	fmt.Println("Enter your email address:")
	fmt.Scan(&userEmail)

	fmt.Println("Enter number of tickets:")
	fmt.Scan(&userTickets)

	return firstName, lastName, userEmail, userTickets
}

func BookTickets(bookings *[]UserData, remainingTickets *uint, userTickets uint, firstName, lastName, userEmail string) {
	*remainingTickets -= userTickets

	*bookings = append(*bookings, UserData{
		firstName: firstName,
		lastName:  lastName,
		email:     userEmail,
		tickets:   userTickets,
	})

	fmt.Printf("Thank you %v %v for booking %v tickets. You will receive a confirmation email at %v\n", firstName, lastName, userTickets, userEmail)
}

func ValidateUserInput(firstName, lastName, userEmail string, userTickets, remainingTickets uint) (bool, bool, bool) {
	isValidName := len(firstName) >= 2 && len(lastName) >= 2
	isValidEmail := strings.Contains(userEmail, "@")
	isValidTicketNumber := userTickets > 0 && userTickets <= remainingTickets
	return isValidName, isValidEmail, isValidTicketNumber
}

func PrintBookings(bookings []UserData) {
	fmt.Println("\nThese are all our bookings:")
	for index, booking := range bookings {
		fmt.Printf("user %v is %v: %v tickets\n", index, booking.firstName, booking.tickets)
	}
}
