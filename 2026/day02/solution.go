/*
Day 2: Fulminating Farmland
Modular arithmetic for distances, map for rearrangement by # of occurrences in inverse order
*/
package main

import (
	"bufio"
	"fmt"
	"os"
)

func check(e error){
	if e != nil {
		panic(e)
	}
}

func distance(instructions string)int{
	var a []int
	for _, r := range instructions{
		r_char := string(r)

		switch r_char {
		case "r":
			a = append(a,0)
		case "o":
			a = append(a,1)
		case "y":
			a = append(a,2)
		case "g":
			a = append(a,3)
		case "b":
			a = append(a,4)
		case "v":
			a = append(a,5)
		}
	}

	last :=0
	ans :=0
	for _, num := range a{

		if(num <= last){
			ans += 6-last
			ans +=num
		}else{
			ans += num-last
		}

		last = num
	}

	return ans
}

func main(){

	path := "input.txt" 

	file, err := os.Open(path)
	check(err)

	scanner := bufio.NewReader(file)
	
	ins, err := scanner.ReadString('\n')
	check(err)

	fmt.Println("Distance before rearrange: ", distance(ins))

	mp := make(map[string]int)

	for _, r :=range(ins){
		mp[string(r)]++
	}

	var new_ins string
	for  _,r:= range("rvbgyo"){
		for mp[string(r)] >0{
			new_ins += string(r)
			mp[string(r)]--
		}
	}

	fmt.Println("Distance after rearrange: ", distance(new_ins))
}



