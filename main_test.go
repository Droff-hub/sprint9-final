package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Тест для generateRandomElements
func TestGenerateRandomElements(t *testing.T) {
	// проверка на нулевой размер – должны получить nil
	empty := generateRandomElements(0)
	assert.Nil(t, empty, "для size 0 ожидается nil")

	// проверка размера 100
	const testSize = 100
	nums := generateRandomElements(testSize)
	assert.Len(t, nums, testSize, "размер слайса не совпадает")

	// проверяем, что все числа неотрицательные
	for _, v := range nums {
		assert.GreaterOrEqual(t, v, 0, "элемент не должен быть отрицательным")
	}
}

// Табличный тест для функции maximum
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
			got := maximum(tt.values)
			assert.Equal(t, tt.want, got, "maximum(%v) = %d, должно быть %d", tt.values, got, tt.want)
		})
	}
}

// Табличный тест для функции maxChunks
func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		want   int
	}{
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{100}, 100},
		{"несколько элементов", []int{5, 1, 9, 3, 7, 2, 8, 4, 6, 0}, 9},
		{"все одинаковые", []int{7, 7, 7, 7, 7}, 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxChunks(tt.values)
			assert.Equal(t, tt.want, got, "maxChunks(%v) = %d, должно быть %d", tt.values, got, tt.want)
		})
	}
}