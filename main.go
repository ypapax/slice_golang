package main

import "log"

func main() {
	a1 := make([]int, 0)
	printSlice(a1, "a1")
	a1 = append(a1, []int{1, 2, 3, 4, 5}...)
	printSlice(a1, "a1")
	//b1 := make([]int, 1)
	//printSlice(b1, "b1")
}

func printSlice(slice []int, caption string) {
	log.Println(caption, len(slice), cap(slice), slice)
}
