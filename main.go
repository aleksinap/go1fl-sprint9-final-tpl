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
	if size == 0 {
		return nil
	}

	s := make([]int, size)

	src := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := range size {
		s[i] = src.Int()
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := (len(data) + CHUNKS - 1) / CHUNKS
	maxValues := make([]int, 0, CHUNKS)

	var wg sync.WaitGroup
	var mu sync.Mutex

	for i := 0; i < len(data); i += chunkSize {
		end := i + chunkSize
		if end > len(data) {
			end = len(data)
		}

		chunk := data[i:end]

		wg.Add(1)
		go func(c []int) {
			defer wg.Done()

			max := maximum(c)

			mu.Lock()
			maxValues = append(maxValues, max)
			mu.Unlock()
		}(chunk)
	}

	wg.Wait()

	finalMax := maximum(maxValues)

	return finalMax
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)

	s := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")

	start := time.Now()
	max := maximum(s)
	elapsed := time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)

	start = time.Now()
	max = maxChunks(s)
	elapsed = time.Since(start).Milliseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)
}
