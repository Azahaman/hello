package main

import "fmt"

func main() {

	arr := [5]int{45, 65, 54, 65, 58}

	fmt.Println(arr[0])

	for index, value := range arr {
		fmt.Println(index, value)

	}

	fmt.Println("Do")
	fmt.Println("----------")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("%+v\n", arr[i])
	}

	for i := 0; i < len(arr); i++ {
		if arr[i] > 50 {
			arr[i] += 1.0
		}
	}

	fmt.Println("")

	fmt.Println("Posle")
	fmt.Println("----------")
	for i := 0; i < len(arr); i++ {
		fmt.Printf("%+v\n", arr[i])
	}
}
