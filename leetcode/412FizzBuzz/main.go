package main

import (
	"fmt"
	"strconv"
)

func fizzBuzz(n int) []string {
	answer := make([]string, n)
	for index := 1; index <= n; index++ {
		if index%3 == 0 && index%5 == 0 {
			answer[index-1] = "FizzBuzz"
		} else if index%3 == 0 {
			answer[index-1] = "Fizz"
		} else if index%5 == 0 {
			answer[index-1] = "Buzz"
		} else {
			answer[index-1] = strconv.Itoa(index)
		}
	}

	return answer
}

func main(){
	n := 15;
	result := fizzBuzz(n)
	fmt.Print(result)
}