# Notes 

Print types
```go
fmt.Printf("conferenceTicket is %T, remainingTicket is %T, conferenceName is %T\n\n", conferenceTickets, remainingTickets, conferenceName)
```

Create an array and create a slice 
```go
// Array type (with a fixed number of elements)
var bookings [50]UserData

// Slice type (without a fixed number of elements)
var bookings []UserData
```

Create a slice of UserData :
```go
var bookings []UserData 
// or 
var bookings = []UserData{} 
// or 
bookings := []UserData{}
```

Create a map (in go, you cannot mix data types with a map)
```go
var userData = make(map[string]string)
userData["firstName"] = "Bob"
userData["lastName"] = "Dylan"
userData["email"] = userEmail
userData["tickets"] = strconv.FormatUint(uint64(userTickets), 10)
```

Create a list of maps
```go
var bookings = make([]map[string]string, 0) 
```

Infinite loop
```go
for {
}
// or 
for true {

}
```

Fields method
```go
conferenceName := "Go Conference"
// strings.Fields(conferenceName) == ["Go", "Conference"]
```

For with index
```go
for index := 0; index < len(bookings); index++ {
	fmt.Printf("%v: %v tickets", bookings[index].firstName, bookings[index].tickets)
}
// or
for index, booking := range bookings {
    fmt.Printf("user %v is %v: %v tickets\n", index, booking.firstName, booking.tickets)
}
```

Wait for the other goroutines
```go
// create Wait Group
var wg = sync.WaitGroup{}

func main(){
    //...
    wg.Add(2)
    go sendTicket()
    go myFunc()
    //...
    wg.Wait()
}

func sendTicket(){
    //...
    wg.Done()
}
```