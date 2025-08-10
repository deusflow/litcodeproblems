package main

import (
	"fmt"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20}
	target := 10
	result := findTarget(nums, target)
	fmt.Println(result)
}

func findTarget(nums []int, target int) []int {
	m := make(map[int]int)

	for i, num := range nums {
		needed := target - num
		if j, ok := m[needed]; ok {
			return []int{j, i}
		}
		m[num] = i
	}
	return []int{}
}
