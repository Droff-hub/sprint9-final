package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000 // количество элементов
	CHUNKS = 8           // количество частей для параллельного поиска
)

// generateRandomElements создаёт слайс случайных чисел.
// Если size == 0, возвращает nil.
func generateRandomElements(size int) []int {
	if size == 0 {
		return nil
	}
	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		numbers[i] = rand.Int() // случайное положительное число
	}
	return numbers
}

// maximum возвращает максимальное число в слайсе.
// Для пустого слайса возвращает 0.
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

// maxChunks разбивает слайс на CHUNKS частей,
// параллельно находит максимум в каждой части,
// затем возвращает общий максимум.
func maxChunks(numbers []int) int {
	if len(numbers) == 0 {
		return 0
	}
	chunkSize := len(numbers) / CHUNKS
	// срез для хранения максимумов каждой части
	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		// границы текущей части
		start := i * chunkSize
		end := (i + 1) * chunkSize
		// последняя часть может быть больше (остаток)
		if i == CHUNKS-1 {
			end = len(numbers)
		}
		wg.Add(1)
		// запускаем горутину для поиска максимума в части
		go func(idx int, part []int) {
			defer wg.Done()
			maxValues[idx] = maximum(part) // используем уже готовую функцию
		}(i, numbers[start:end])
	}
	wg.Wait()

	// общий максимум – это максимум среди максимумов частей
	return maximum(maxValues)
}

func main() {
	// запускаем генератор случайных чисел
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