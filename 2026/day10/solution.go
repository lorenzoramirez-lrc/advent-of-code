/*
Day 8: Word Pass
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

type Coord struct{
	x int
	y int
}

var region []string
var visited [][]bool
var distance[][]int
var rows,cols int

func enqueue(queue []Coord, element Coord) []Coord{
	queue = append(queue, element)
	return queue
}

func dequeue(queue []Coord) (Coord, []Coord) {
	element := queue[0] 
	if len(queue) == 1 {
		var tmp = []Coord{}
		return element, tmp

	}
	return element, queue[1:] 
}

func wall(c Coord) bool {
	if region[c.x][c.y] == '#' { return true}

	return false
}

func valid(c Coord) bool{

	if(c.x >= rows || c.x < 0){return false}
	if(c.y >= cols || c.y < 0){return false}

	return true
}


var moves []Coord

func bfs(c Coord) int{


	var q []Coord
	q = enqueue(q, c)
	visited[c.x][c.y] = true
	distance[c.x][c.y] = 0

	var actual Coord
	for len(q) > 0 {
		actual, q = dequeue(q)

		for _, m := range(moves){

			nc := Coord{actual.x + m.x, actual.y + m.y}

			if valid(nc) && !wall(nc) && !visited[nc.x][nc.y]{
				q = enqueue(q, nc)
				visited[nc.x][nc.y] = true
				distance[nc.x][nc.y] = distance[actual.x][actual.y] +1

				if(region[nc.x][nc.y] == 'S'){ return distance[nc.x][nc.y]}
			}
		}
	}


	return 0
}

func processRegion() int{


	rows = len(region)
	cols = len(region[0])



	visited = make([][]bool, rows)

	for i := range (visited){
		visited[i] = make([]bool, cols)
	}
	distance = make([][]int, rows)

	for i := range (distance){
		distance[i] = make([]int, cols)
	}

	var Coords []Coord


	for i := range rows{
		for j := range cols{
			if region[i][j]=='@'{
				Coords = append(Coords, Coord{i,j})
			}
		}
	}

	sum := 0
	
	for _, c := range Coords{
		sum += bfs(c)
	}


	return sum
}

func main(){

	path := os.Args[1]

	file, err := os.Open(path)
	check(err)

	scanner := bufio.NewScanner(file)

	moves = append(moves,Coord{-1,0})
	moves = append(moves,Coord{1,0})
	moves = append(moves,Coord{0,-1})
	moves = append(moves,Coord{0,1})


	total :=1
	for scanner.Scan(){
		line := scanner.Text()


		if len(line) > 0{
			region = append(region, line)
		}else{
			total *= processRegion()

			region = region[:0]
			visited = visited[:0]
			distance= distance[:0]

		}
	}
	total *= processRegion()
	check(scanner.Err())


	fmt.Printf("Minimum distances multiplied: %d\n",total)
}
