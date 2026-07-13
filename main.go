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

// generateRandomElements generates random elements.
func generateRandomElements(size int) []int {
	// проверка на нулевой или отрицательный размер
	if size <= 0 {
		return []int{}
	}

	// генератор случайных чисел с на основе текущего времени
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))

	// создание слайса, указанного размера
	data := make([]int, size)

	// заполнение слайса случайными числами
	for i := range data {
		data[i] = rnd.Int()
	}

	return data
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// проверка на пустой слайс
	if len(data) == 0 {
		return 0
	}

	// нахождение максимального элемента
	max := data[0]

	for _, v := range data {
		if v > max {
			max = v
		}
	}

	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// проверка на пустой слайс
	if len(data) == 0 {
		return 0
	}

	// размер каждой части слайса
	chunkSize := len(data) / CHUNKS

	// слайс для хранения максимумов
	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup

	// запуск горутин
	for i := range CHUNKS {
		// начальный индекс
		start := i * chunkSize
		// конечный индекс
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)

		go func(i, start, end int) {
			defer wg.Done()

			// нахождение максимума в части слайса
			chunk := data[start:end]
			maxValues[i] = maximum(chunk)

		}(i, start, end)

	}

	wg.Wait()

	return maximum(maxValues)

}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	data := generateRandomElements(SIZE) // создание слайса

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
