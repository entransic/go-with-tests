package main

func Sum(nums []int) int {
	total := 0
	for i := range len(nums) {
		total += nums[i]
	}
	return total
}
