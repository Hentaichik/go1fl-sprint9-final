package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000
	CHUNKS = 8

	// maxRandomValue — верхняя граница генерируемых значений (включительно).
	maxRandomValue = math.MaxInt32
)

// generateRandomElements generates random elements.
// Все числа положительные (от 1 до maxRandomValue).
// Для size <= 0 возвращается пустой слайс.
func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}

	data := make([]int, size)
	for i := range data {
		// rand.Intn возвращает число от 0 до maxRandomValue-1, поэтому прибавляем 1
		data[i] = rand.Intn(maxRandomValue) + 1
	}

	return data
}

// maximum returns the maximum number of elements.
// Для пустого (или nil) слайса возвращает 0: все сгенерированные числа положительные,
// поэтому 0 не может быть настоящим максимумом.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}

	maxValue := data[0]
	for _, value := range data[1:] {
		if value > maxValue {
			maxValue = value
		}
	}

	return maxValue
}

// maxChunks returns the maximum number of elements in a chunks.
// Слайс делится на CHUNKS частей, максимум каждой части ищется в своей горутине.
func maxChunks(data []int) int {
	// слайс слишком короткий, чтобы делить на части (включая пустой и nil)
	if len(data) < CHUNKS {
		return maximum(data)
	}

	chunkSize := len(data) / CHUNKS
	chunkMaximums := make([]int, CHUNKS)

	var wg sync.WaitGroup
	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			// последняя часть забирает остаток, если длина не делится на CHUNKS без остатка
			end = len(data)
		}

		wg.Add(1)
		go func(index int, chunk []int) {
			defer wg.Done()
			// каждая горутина пишет только в свой элемент слайса, поэтому гонки нет
			chunkMaximums[index] = maximum(chunk)
		}(i, data[start:end])
	}
	wg.Wait()

	return maximum(chunkMaximums)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	data := generateRandomElements(SIZE)
	if len(data) == 0 {
		fmt.Println("Нет данных для поиска максимума")
		return
	}

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	maxValue := maximum(data)
	elapsed := time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed.Microseconds())

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	maxValue = maxChunks(data)
	elapsed = time.Since(start)

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d мкс\n", maxValue, elapsed.Microseconds())
}
