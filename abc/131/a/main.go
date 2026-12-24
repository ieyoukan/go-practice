package main

import "fmt"

func main() {
	var s string
	fmt.Scan(&s)
	isBad := false
	beforeC := ' '
	for _, c := range s {
		if beforeC == c {
			isBad = true
			break
		}
		beforeC = c
	}
	if isBad == true {
		fmt.Println("Bad")
	} else {
		fmt.Println("Good")
	}
}
