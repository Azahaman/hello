package main

import "fmt"

type User struct {
	Name    string
	Rating  float64
	Premium bool
}

func main() {

	arr := [5]User{
		{
			Name:    "Andrei",
			Rating:  6.5,
			Premium: true,
		},

		{
			Name:    "Sergei",
			Rating:  7.8,
			Premium: false,
		},

		{
			Name:    "Igor",
			Rating:  6.7,
			Premium: true,
		},

		{
			Name:    "Petya",
			Rating:  3.7,
			Premium: true,
		},

		{
			Name:    "Anton",
			Rating:  5.1,
			Premium: false,
		},
	}

	for index, value := range arr {
		fmt.Println(index, value)

	}

	/*fmt.Println("Do")
	fmt.Println("----------")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("%+v\n", arr[i])
	}

	for i := 0; i < len(arr); i++ {
		if arr[i].Premium {
			arr[i].Rating += 1.0
		}
	}

	fmt.Println("")

	fmt.Println("Posle")
	fmt.Println("----------")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("%+v\n", arr[i])
	}*/
}
