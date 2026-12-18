package main

import "fmt"

type User struct {
	Name    string
	Rating  float64
	Premium bool
}

func main() {

	arr := []User{
		{
			Name:    "Ivan",
			Rating:  6.4,
			Premium: true,
		},
		{
			Name:    "Sanya",
			Rating:  5.7,
			Premium: false,
		},
		{
			Name:    "Artem",
			Rating:  2.9,
			Premium: false,
		},
	}

	arr = append(arr, User{
		Name:    "Andrei",
		Rating:  5.8,
		Premium: true,
	},
	)

	for index, value := range arr {
		fmt.Println(index, value)

	}

}
