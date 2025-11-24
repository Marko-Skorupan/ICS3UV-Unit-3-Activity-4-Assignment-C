/*
 * @author Marko Skorupan
 * @version 1.0.0
 *@date 2025-11-22
 * @fileoverview "Ask the user for their name, age, and student status (true/false)"
 */

package main

import "fmt"

func main () {
	var name string
	var age int
	var student bool

	fmt.Println("Enter your name:")
	fmt.Scanln(&name)

	fmt.Println("Enter your age:")
	fmt.Scanln(&age)

	fmt.Println("Are you a student? (true/false)")
	fmt.Scanln(&student)

	if student && age >= 13 && age <= 19 {
		fmt.Println("Student", name, "is a teenager.")
	}else if student && age >= 5 && age <= 12 {
		fmt.Println("Student", name, "is a child.")
	}else if !student && age >= 20 && age <= 30 {
		fmt.Println(name, "is a young adult.")
	}else {
		fmt.Println(name, "is in a differnet life stage.")
	}

	fmt.Println("\nDone.")
}

