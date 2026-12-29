package main

import (
	"fmt"
	"math"
	"testing"
)

// sequentialData возвращает слайс 1, 2, ..., size. Максимум лежит в самом конце.
func sequentialData(size int) []int {
	data := make([]int, size)
	for i := range data {
		data[i] = i + 1
	}
	return data
}

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		wantSize int
	}{
		{"отрицательный размер", -5, 0},
		{"нулевой размер", 0, 0},
		{"один элемент", 1, 1},
		{"десять элементов", 10, 10},
		{"тысяча элементов", 1000, 1000},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := generateRandomElements(tc.size)

			if got == nil {
				t.Fatal("вернулся nil, ожидался слайс")
			}
			if len(got) != tc.wantSize {
				t.Fatalf("длина слайса: получили %d, ожидали %d", len(got), tc.wantSize)
			}
			for i, value := range got {
				if value < 1 || value > maxRandomValue {
					t.Errorf("элемент %d вне диапазона [1; %d]: %d", i, maxRandomValue, value)
				}
			}
		})
	}
}

func TestGenerateRandomElementsAreNotConstant(t *testing.T) {
	data := generateRandomElements(1000)

	for _, value := range data[1:] {
		if value != data[0] {
			return
		}
	}
	t.Fatal("все элементы одинаковые, ожидались случайные числа")
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{"nil-слайс", nil, 0},
		{"пустой слайс", []int{}, 0},
		{"один элемент", []int{7}, 7},
		{"два элемента, максимум второй", []int{1, 2}, 2},
		{"два элемента, максимум первый", []int{2, 1}, 2},
		{"одинаковые элементы", []int{3, 3, 3}, 3},
		{"максимум в начале", []int{9, 1, 2, 3}, 9},
		{"максимум в середине", []int{1, 2, 9, 3, 4}, 9},
		{"максимум в конце", []int{1, 2, 3, 9}, 9},
		{"неупорядоченные числа", []int{5, 100, 3, 42, 77, 1}, 100},
		{"максимально возможное значение", []int{1, math.MaxInt32, 2}, math.MaxInt32},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := maximum(tc.data); got != tc.want {
				t.Errorf("получили %d, ожидали %d", got, tc.want)
			}
		})
	}
}

func TestMaxChunksMaximumAtEnd(t *testing.T) {
	// размеры вокруг границ: пустой слайс, меньше CHUNKS, ровно CHUNKS,
	// длины, которые не делятся на CHUNKS нацело
	sizes := []int{0, 1, CHUNKS - 1, CHUNKS, CHUNKS + 1, 2*CHUNKS - 1, 2*CHUNKS + 3, 100, 1000, 1001}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("размер %d", size), func(t *testing.T) {
			// максимум лежит в самом последнем элементе: если остаток после деления
			// на части потерян, тест это обнаружит
			if got := maxChunks(sequentialData(size)); got != size {
				t.Errorf("получили %d, ожидали %d", got, size)
			}
		})
	}
}

func TestMaxChunksMaximumAtStartAndMiddle(t *testing.T) {
	sizes := []int{1, CHUNKS - 1, CHUNKS, CHUNKS + 1, 2*CHUNKS + 3, 1000, 1001}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("максимум в начале, размер %d", size), func(t *testing.T) {
			data := make([]int, size)
			for i := range data {
				data[i] = size - i
			}
			if got := maxChunks(data); got != size {
				t.Errorf("получили %d, ожидали %d", got, size)
			}
		})

		t.Run(fmt.Sprintf("максимум в середине, размер %d", size), func(t *testing.T) {
			data := sequentialData(size)
			data[size/2] = size + 100
			if got := maxChunks(data); got != size+100 {
				t.Errorf("получили %d, ожидали %d", got, size+100)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	for _, size := range []int{0, 1, 7, 8, 9, 1000, 12345, 100_003} {
		t.Run(fmt.Sprintf("размер %d", size), func(t *testing.T) {
			data := generateRandomElements(size)

			want := maximum(data)
			if got := maxChunks(data); got != want {
				t.Errorf("maxChunks вернул %d, а maximum — %d", got, want)
			}
		})
	}
}