package main

import (
	"fmt"

	"github.com/nuris08778-maker/ap1-assignment1/task1/isbn"
)

func main() {
	list := []string{"0306406152", "0-306-40615-2", "0306406153", "123456789X", "123456789x", "1234567890", "030640615"}
	for _, s := range list {
		res := "invalid"
		if isbn.Valid10(s) {
			res = "valid"
		}
		fmt.Printf("%-15s%s\n", s, res)
	}

	for _, s := range []string{"030640615", "123456789", "12345678a"} {
		d, ok := isbn.CheckDigit(s)
		if ok {
			fmt.Printf("check digit for %s is %c\n", s, d)
		} else {
			fmt.Printf("check digit for %s: invalid input\n", s)
		}
	}
}
