/*
Day 5: Perilous Pier
First: Complete Search over the buttons
Second: Applied all instructions to all values generated until that moment until quantity
of distinct number became constant
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func check(e error){
	if e != nil {
		panic(e)
	}
}

var instructions []string
var mp_1 map[int]bool
var mp_2 map[int]bool

func process(ins string, result int)int{

	before  := result


	if(ins == "oct"){
		octal,err := strconv.Atoi(strconv.FormatInt(int64(result), 8))
		check(err)
		result =octal
	}else if( ins == "bksp"){
		result /= 10
	}else if(len(ins)==4){
		res_s := []byte(strconv.Itoa(result))

		for i:= range(res_s) {
			if(res_s[i] == ins[0]){
				res_s[i] = ins[3]
			}
		}
		res , err := strconv.Atoi(string(res_s))
		check(err)

		result = res

	}else if(ins[0]=='/'){
		i,err := strconv.Atoi(string(ins[1]))
		check(err)
		result /=i

	}else if(ins[0]=='*'){
		i,err := strconv.Atoi(string(ins[1]))
		check(err)
		result *=i
	}else{
		i,err := strconv.Atoi(string(ins[0]))
		check(err)
		result = result*10 + i
	}

	after := strconv.Itoa(result) 

	if(len(after) >4){
		return before
	}

	return result

}


func search(i, result int){
	if(i == 3){
		mp_1[result] = true
		return
	}

	for _, ins :=range instructions{
		search(i+1, process(ins,result))
	}
}



func main(){

	path := "input.txt" 

	file, err := os.Open(path)
	check(err)

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line:= scanner.Text()
	for _, ins := range strings.Split(line, " "){
		instructions = append(instructions, strings.Trim(ins, "[]"))
	}

	mp_1 = make(map[int]bool)
	mp_2 = make(map[int]bool)
	var three_buttons int

	search(0, 0)
	for key := range mp_1{
		three_buttons+=key
	}

	last_size :=0

	mp_2[0] =true

	for {
		for key :=range mp_2{
			for _,ins := range instructions{
				mp_2[process(ins, key)] = true
			}
		}


		if(last_size == len(mp_2)){
			break
		}

		last_size = len(mp_2)

	}


	unlimited_buttons:=0
	for key := range mp_2{
		unlimited_buttons+=key
	}
		
	fmt.Println("Max three button pressess: ", three_buttons)
	fmt.Println("Unlimited button pressess with only four digits: ", unlimited_buttons)
}
