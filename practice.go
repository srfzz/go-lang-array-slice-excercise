package main

import (
	"fmt"
)

type Product struct {
	title string
	id    int64
	price float64
}

func main() {
	hobbies := [3]string{"eating", "dancing", "doomscrooling"}
	fmt.Println(hobbies)
	fmt.Println(hobbies[0])
	newHobbies := hobbies[1:]
	fmt.Println(newHobbies)
	// 3
	newHobby := hobbies[:2]
	fmt.Println(newHobby)
	newHobby = hobbies[1:]
	fmt.Println(newHobby)
	// create a dynamic array that that contain course goals that conati lateslt two goals
	goals := []string{"swordsman", "master blacksmith"}
	fmt.Println(goals)
	goals[1] = "superman"
	goals = append(goals, "master-blacksmiths")
	fmt.Println(goals)

	// 7u
	product := []Product{
		{
			"apple",
			1,
			12.00,
		},
		{
			"mango",
			2,
			33.25,
		},
	}
	product = append(product, Product{
		"aalu",
		3,
		23.00,
	})
	fmt.Println(product)
}
