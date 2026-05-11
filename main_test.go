package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	// проверка на нулевой размер
	empty := generateRandomElements(0)
	if len(empty) != 0 {
		t.Errorf("empty slice length = %d, want 0", len(empty))
	}

	// проверка размера 100
	const testSize = 100
	nums := generateRandomElements(testSize)
	if len(nums) != testSize {
		t.Errorf("slice length = %d, want %d", len(nums), testSize)
	}

	// проверка, что все числа положительные
	for i, v := range nums {
		if v <= 0 {
			t.Errorf("element at index %d is %d, want >0", i, v)
		}
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   int
	}{
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{42}, 42},
		{"два элемента, возрастание", []int{10, 20}, 20},
		{"два элемента, убывание", []int{99, 1}, 99},
		{"несколько элементов", []int{5, 77, 12, 88, 3}, 88},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.values); got != tt.want {
				t.Errorf("maximum() = %d, want %d", got, tt.want)
			}
		})
	}
}
