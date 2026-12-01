/*
Day 1: Dusty Shed
Created a map and sorted the key:value pairs by number of appereance-> Obtained the first and last ID's
*/

package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func check(e error){
	if e != nil {
		panic(e)
	}
}

type Pair struct{
	id int
	occurences int
}


func main(){

	path := "data/day01.in"

	file, err := os.ReadFile(string(path))
	check(err)

	mp := make(map[int]int)

	r := strings.NewReader(string(file))
	scanner := bufio.NewScanner(r)
    scanner.Split(bufio.ScanWords)

    for scanner.Scan() {
        x, err := strconv.Atoi(scanner.Text())
		check(err)
		mp[x] += 1
    }
	var values []Pair
	for key, value := range mp{
		values = append(values, Pair{key,value})
	}

	sort.Slice(values, func(i, j int) bool {
		return values[i].occurences > values[j].occurences
	})

	resultMost :=1
	resultLeast:=1
	lenght := len(values)-1

	for i:=range(3){
		resultMost *= values[i].id
		resultLeast *= values[lenght-i].id
	}

	fmt.Println("Three Most Common ID's: ", resultMost)
	fmt.Println("Three Least Common ID's: ", resultLeast)

}
