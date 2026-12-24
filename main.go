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
	if size <= 0 {
		return nil
	}

	arr := make([]int, size)
	for i := range arr {
		arr[i] = rand.Intn(100) + 1
	}

	return arr
}

// maximum returns the maximum number of elements.
func maximum(data []int) int {
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}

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
	// ваш код здесь
	if len(data) == 0 {
		return 0
	}
	sizeChunk := len(data) / CHUNKS
	var wg sync.WaitGroup
	arr8 := make([]int, CHUNKS)

	for i := 0; i < CHUNKS; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()

			start := i * sizeChunk
			end := start + sizeChunk
			if start == end {
				return
			}
			max := data[start]
			for _, v := range data[start:end] {
				if v > max {
					max = v
				}
			}
			arr8[i] = max
		}(i)
	}

	wg.Wait()
	max := arr8[0]
	for _, v := range arr8 {
		if v > max {
			max = v
		}
	}

	return max
}

func main() {
	fmt.Printf("Генерируем %d целых чисел\n", SIZE)
	slice := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	now := time.Now()
	max := maximum(slice)
	elapsed := time.Since(now).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mcs\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	now = time.Now()
	max = maxChunks(slice)
	elapsed = time.Since(now).Microseconds()

	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d mcs\n", max, elapsed)
}
