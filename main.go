package main

import "fmt"

func main() {

	arr := []int{45, 65, 54, 65, 58}

	for index, value := range arr {
		fmt.Println(index, value)

	}

	arr = append(arr, 99999999)
}
