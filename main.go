package main

import "log"

func main() {
	a1 := make([]int, 0)
	printSlice(a1, "a1") // a1 0 0 []
	a1 = append(a1, []int{1, 2, 3, 4, 5}...)
	printSlice(a1, "a1") // a1 5 6 [1 2 3 4 5] - capacity is 6 here!!!
}

func printSlice(slice []int, caption string) {
	log.Println(caption, len(slice), cap(slice), slice)
}
