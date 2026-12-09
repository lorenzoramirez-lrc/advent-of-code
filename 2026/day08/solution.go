/*
Day 8: Word Pass
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func check(e error){
	if e != nil {
		panic(e)
	}
}

func solve(seed []byte, start int, lenght int) string{


	i := 0
	size :=1
	for len(seed) < start+lenght {
		actual := make([]byte, len(seed[i: i+size]))

		copy(actual, seed[i:i+size])


		slices.Reverse(actual)


		seed = append(seed, actual...)

		i++
		size++


		fmt.Println(string(seed))
	}

	return string(seed[start -1: start + lenght -1])

}

func main(){

	path := os.Args[1]

	file, err := os.Open(path)
	check(err)

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	seedLine := strings.Split(scanner.Text(), " ")
	seed := seedLine[1]
	
	scanner.Scan()
	startLine := strings.Split(scanner.Text(), " ")
	start,_ := strconv.Atoi(startLine[2])

	scanner.Scan()
	lenghtLine:= strings.Split(scanner.Text(), " ")
	lenght,_ := strconv.Atoi(lenghtLine[2])

	check(scanner.Err())


	fmt.Println(solve([]byte(seed), start, lenght))

}
