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

	src := rand.NewSource(time.Now().Unix())

	s := make([]int, size)

	for i := range size {
		randomNumber := src.Int63()
		s[i] = int(randomNumber)
	}
	return s
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	if len(data) == 0 || data == nil {
		return 0
	}
	var max int
	for _, v := range data {
		if v > max {
			max = v
		}
	}
	return max
}

// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 || data == nil {
		return 0
	}
	chunkSize := len(data) / CHUNKS
	maxValues := make([]int, CHUNKS)

	var wg sync.WaitGroup
	wg.Add(CHUNKS)

	for i := range CHUNKS {
		start := i * chunkSize
		end := start + chunkSize
		if i == CHUNKS-1 {
			end = len(data)
		}

		go func(i, start, end int) {
			defer wg.Done()
			max := data[start]
			for _, v := range data[start:end] {
				if v > max {
					max = v
				}
			}
			maxValues[i] = max
		}(i, start, end)
	}

	wg.Wait()

	finalMax := maxValues[0]
	for _, v := range maxValues[1:] {
		if v > finalMax {
			finalMax = v
		}
	}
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
