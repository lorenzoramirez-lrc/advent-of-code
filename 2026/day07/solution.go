/*
Day 7: Lava Flows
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

type Coords struct{
	x int
	y int
	between bool
	dep1 string
	dep2 string
}

var info map[string]*Coords

func enqueue(queue []string, element string) []string{
	queue = append(queue, element)
	return queue
}

func dequeue(queue []string) (string, []string) {
	element := queue[0] 
	if len(queue) == 1 {
		var tmp = []string{}
		return element, tmp
	}
	return element, queue[1:] 
}


func process(line string){
	connection := strings.Split(line, " ")


	switch len(connection){

	case 4:
		coords := strings.Split(connection[3],",")
		x, err := strconv.Atoi(coords[0])
		check(err)
		y, err := strconv.Atoi(coords[1])
		check(err)

		info[connection[0]] = &Coords{x,y, false,  "",""}

	case 5:
		coords := strings.Split(connection[2],",")
		x, err := strconv.Atoi(coords[0])
		check(err)
		y, err := strconv.Atoi(coords[1])
		check(err)

		info[connection[0]] = &Coords{x,y, false, connection[4],""}
	case 6:
		info[connection[0]] = &Coords{0,0, true,  connection[3],connection[5]}
	}
}


func midpoint(x1,y1, x2,y2 int)(int,int){

	x := (x1+x2)/2	
	y := (y1+y2)/2	

	return x,y
}


func resolve(curr string) {


	if (info[curr].dep1 =="" && info[curr].dep2 == "") {return}

	d1 :=info[curr].dep1
	d2 :=info[curr].dep2

	if(info[curr].between){

		resolve(d1)
		resolve(d2)

		x,y  := midpoint(info[d1].x , info[d1].y, info[d2].x , info[d2].y)

		info[curr].x = x
		info[curr].y = y

		return
	}

	resolve(d1)

	info[curr].x += info[d1].x
	info[curr].y += info[d1].y

}


func main(){

	info = make(map[string]*Coords)

	path := "input.txt" 

	file, err := os.Open(path)
	check(err)

	scanner := bufio.NewScanner(file)

	for scanner.Scan(){
		line := scanner.Text()
		process(line)
	}
	check(scanner.Err())

	resolve("SHOVEL")

	fmt.Println("Location Shovel:", info["SHOVEL"].x,"," ,info["SHOVEL"].y)
}
