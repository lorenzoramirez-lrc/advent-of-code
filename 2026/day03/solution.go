/*
Day 3: Foggy Forest

*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"io"
)

func check(e error){
	if e != nil {
		panic(e)
	}
}

type coords struct{
	x int
	y int
}

func valid(i,j int) bool{
	if (i<0 || i>=n){return false}
	if (j<0 || j>=m){return false}

	return true
}

func search(i,j int, right bool, cd []coords )[]coords {
	if(!valid(i,j)){return cd}

	if(forest[i][j] == '#'){
		cd = append(cd, coords{i,j})
	}
	if(right){
		cd = search(i,j+1, right, cd)
	}else{
		cd = search(i+1,j, right, cd)
	}

	return cd
}

func AbsInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func distance(i,j, ni,nj int) int{
	return AbsInt(ni-i) + AbsInt(nj - j)
}


var forest []string
var n, m int


func main(){

	path := "input.txt"

	file, err := os.Open(path)
	check(err)


	scanner := bufio.NewReader(file)
	
	for {
		line, err := scanner.ReadString('\n')
		if err == io.EOF{
			break
		}else{
			check(err)
		}
		forest = append(forest,line)
	}

	n = len(forest)
	m = len(forest[0])

	ans :=0

	for i :=0 ; i< n; i++{
		for j:=0 ; j< m; j++{
			if(forest[i][j] == '#'){
				var right []coords
				var down[]coords
				right = search(i, j+1, true, right)
				down  = search(i+1,j, false, down)
				for(len(right) >0 && len(down) >0 ){
					ri := right[0].x
					rj := right[0].y
					di := down[0].x
					dj := down[0].y

					disdown := distance(i,j, di,dj)
					disright := distance(i,j, ri,rj)


					if(disdown == disright ){
						if(forest[di][rj] == '#'){
							ans++
						}
						down = down[1:]
						right = right[1:]
					}else if(disdown < disright){
						down = down[1:]
					}else{
						right = right[1:]
					}
				}
			}
		}
	}

	fmt.Println(ans)

}

