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
	// ваш код здесь
	if size == 0 {
		return []int{}
	}
	sl := make([]int, size)

	for i := 0; i < size; i++ {
		sl[i] = rand.Intn(size)
	}

	return sl
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

	maxNum := 0

	for _, item := range data {
		if item > maxNum {
			maxNum = item
		}
	}

	return maxNum
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	// ваш код здесь
	chSize := len(data) / CHUNKS

	var wg sync.WaitGroup

	results := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)

		startCh := i * chSize
		endCh := startCh + chSize

		if i == CHUNKS-1 {
			endCh = len(data)
		}

		go func(ind int, sl []int) {
			defer wg.Done()
			results[ind] = maximum(sl)
		}(i, data[startCh:endCh])
	}

	wg.Wait()

	return maximum(results)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь
	numsSlice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	// ваш код здесь
	start := time.Now()
	max := maximum(numsSlice)
	elapsed := time.Since(start).Milliseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков", CHUNKS)
	// ваш код здесь
	start = time.Now()
	max = maxChunks(numsSlice)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
