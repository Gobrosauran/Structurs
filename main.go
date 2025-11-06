package main

import "fmt"

type Users struct {
	Name        string
	Age         int
	City        string
	Phonenumber string
}

func main() {
	user1 := Users{}
	user1 = Newuser("Alice", 23, "New York", "123-456-7890")
	fmt.Println("User Detalils:")
	fmt.Println("Name:", user1.Name)
	fmt.Println("Age:", user1.Age)
	fmt.Println("City:", user1.City)
	fmt.Println("Phone Number:", user1.Phonenumber)

}
func Newuser(name string, age int, city string, phonenumber string) Users {
	fmt.Println("Creating a new user")

	return Users{
		Name:        name,
		Age:         age,
		City:        city,
		Phonenumber: phonenumber,
	}
}
