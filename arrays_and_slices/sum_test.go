package main

import "testing"

func TestSum(t *testing.T) {

	t.Run("test 5 numbers", func(t *testing.T) {

		nums := []int{1, 2, 3, 4, 5}

		got := Sum(nums)
		want := 15

		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})

	t.Run("testing 3 numbers", func(t *testing.T) {
		nums := []int{1, 2, 3}

		got := Sum(nums)
		want := 6

		if got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}
