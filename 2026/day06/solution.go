/*
Day 6: Obscured Airfield
*/
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func check(e error){
	if e != nil {
		panic(e)
	}
}

var adj map[int][]int
var high_num int
var mid_distance int

func enqueue(queue []int, element int) []int {
	queue = append(queue, element)
	return queue
}

func dequeue(queue []int) (int, []int) {
	element := queue[0] 
	if len(queue) == 1 {
		var tmp = []int{}
		return element, tmp

	}
	return element, queue[1:] 
}

type Coords struct{
	x int
	y int
}


func bfs(start int) (int, []int){

	distance := make([]int, high_num+1)
	visited := make([]bool, high_num+1)

	var q = make([]int, 0)

	visited[start] = true
	distance[start] = 0
	q = enqueue(q, start)

	var acc int
	for(len(q) >0 ){
		acc, q = dequeue(q)

		for _, x := range adj[acc]{
			if(!visited[x]){
				visited[x] = true
				distance[x] = distance[acc]+1
				q = enqueue(q, x)
			}
		}
	}

	var ans []int

	for i, dis := range distance{
		if(dis == mid_distance){
			ans = append(ans, i)
		}
	}

	return distance[2026],ans
}

func points(c Coords, dis int) map[Coords]bool{

	point := make(map[Coords]bool)
	for i := 0; i<=dis; i++{
		nx := i
		ny := dis - i

		point[Coords{c.x+nx, c.y+ny}] = true
		point[Coords{c.x-nx, c.y-ny}] = true
		point[Coords{c.x+nx, c.y-ny}] = true
		point[Coords{c.x-nx, c.y+ny}] = true
	}

	return point

}

func main(){

	adj = make(map[int][]int)

	path := "input.txt" 

	file, err := os.Open(path)
	check(err)

	scanner := bufio.NewScanner(file)

	high_num = -1
	for scanner.Scan(){
		line := scanner.Text()
		connection := strings.Split(line, "-")

		a,err := strconv.Atoi(connection[0])
		check(err)

		high_num  = max(a,high_num)

		for _, b := range strings.Split(connection[1], ","){
			b_int , err   := strconv.Atoi(b)
			check(err)
			high_num  = max(b_int,high_num)
			adj[a] = append(adj[a],b_int)
			adj[b_int] = append(adj[b_int],a)
		}
	}
	check(scanner.Err())

	var conn2 [4]int
	i:=0
	for key := range(adj){
		if(len(adj[key]) == 2){
			conn2[i] =  key
			i++
		}
	}

	side := math.Sqrt(float64(len(adj)))
	mid_distance = int(side)-1


	apperance := make(map[int]int)

	for _, corner := range conn2{
		_, distance4 := bfs(corner)
		for _, el:= range distance4{

			apperance[el]++
		}
	}

	var center_light int
	for key, val := range apperance{
		if(val == 4){
			center_light= key
			break
		}
	}


	//distance1 , _ := bfs(1)
	//c1 := Coords{47,30}
	//distance2 , _ := bfs(2)
	//c2 := Coords{29,59}
	//distance3 , _ := bfs(3)
	//c3 := Coords{56,35}


	fmt.Println("Light in middle of grid: ", center_light)

}
