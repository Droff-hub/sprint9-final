package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8
)

// generateRandomElements создаёт слайс случайных целых чисел.
func generateRandomElements(size int) []int {
	if size == 0 {
		return []int{}
	}
	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		numbers[i] = rand.Intn(1000000000) + 1 // от 1 до 1 млрд
	}
	return numbers
}

// maximum находит максимальное число в слайсе.
func maximum(numbers []int) int {
	if len(numbers) == 0 {
		return 0
	}
	max := numbers[0]
	for i := 1; i < len(numbers); i++ {
		if numbers[i] > max {
			max = numbers[i]
		}
	}
	return max
}

// maxChunks находит максимум, разбивая слайс на 8 частей и используя горутины.
func maxChunks(numbers []int) int {
	if len(numbers) == 0 {
		return 0
	}
	chunkSize := len(numbers) / CHUNKS
	// срез для хранения максимумов каждой части
	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		// определяем границы части
		start := i * chunkSize
		end := (i + 1) * chunkSize
		// последняя часть может быть больше из-за остатка
		if i == CHUNKS-1 {
			end = len(numbers)
		}
		wg.Add(1)
		go func(idx int, part []int) {
			defer wg.Done()
			// находим максимум в этой части
			m := part[0]
			for j := 1; j < len(part); j++ {
				if part[j] > m {
					m = part[j]
				}
			}
			maxValues[idx] = m
		}(i, numbers[start:end])
	}
	wg.Wait()

	// ищем максимум среди полученных значений
	result := maxValues[0]
	for k := 1; k < len(maxValues); k++ {
		if maxValues[k] > result {
			result = maxValues[k]
		}
	}
	return result
}

func main() {
	// инициализируем генератор случайных чисел
	rand.Seed(time.Now().UnixNano())

	fmt.Printf("Генерируем %d целых чисел...\n", SIZE)
	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max1 := maximum(data)
	elapsed1 := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max1, elapsed1)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max2 := maxChunks(data)
	elapsed2 := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max2, elapsed2)
}
