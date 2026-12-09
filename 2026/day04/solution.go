/*
Day 4: Perilous Pier

*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func check(e error){
	if e != nil {
		panic(e)
	}
}

func process(st string)int{


	for i := range st{
		copy := []byte(st[0:i+1])

		valid :=true
		for j:=0 ;  j<= len(st) - len(copy); j+= len(copy){
			sccopy := st[j: j+len(copy)]

			for k:= range len(copy){

				if(copy[k] == '?' && sccopy[k] != '?' ){
					copy[k] = sccopy[k]
					continue
				}


				if(sccopy[k] == '?'){ 
					continue
				}

				if(copy[k] != sccopy[k]){
					valid = false
					break
				}
					
			}
		}

		if(!valid){
			continue
		}

		res  := len(st)%len(copy)

		sccopy := st[len(st)-res:]

		for k := range res{

			if(copy[k] == '?' && sccopy[k] != '?' ){
				copy[k] = sccopy[k]
				continue
			}

			if(sccopy[k] == '?'){ 
				continue
			}

			if(copy[k] != sccopy[k]){
				valid = false
				break
			}


		}

		if(!valid){
			continue
		}


		return len(copy)
	}

	return 0

}


func main(){

	path := "input.txt" 

	file, err := os.Open(path)
	check(err)

	scanner := bufio.NewScanner(file)

	var long strings.Builder


	ans :=0
	for scanner.Scan(){
		line := scanner.Text()

		long.WriteString(line)

		ans += process(line)

	}
	check(scanner.Err())

	fmt.Println("Different Barcodes: ", ans)
	fmt.Println("One Barcode: ", process(long.String()))

}

