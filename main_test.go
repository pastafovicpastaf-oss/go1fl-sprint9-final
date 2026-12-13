package main

import (
	"fmt"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name      string
		size      int
		wantLen   int
		wantEmpty bool
	}{
		{name: "ноль", size: 0, wantLen: 0, wantEmpty: true},
		{name: "отрицательный размер", size: -10, wantLen: 0, wantEmpty: true},
		{name: "один элемент", size: 1, wantLen: 1},
		{name: "небольшой слайс", size: 100, wantLen: 100},
		{name: "средний слайс", size: 10_000, wantLen: 10_000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if tt.wantEmpty {
				if len(got) != 0 {
					t.Fatalf("generateRandomElements(%d): получен слайс длиной %d, ожидался пустой", tt.size, len(got))
				}
				return
			}

			if len(got) != tt.wantLen {
				t.Fatalf("generateRandomElements(%d): получена длина %d, ожидалась %d", tt.size, len(got), tt.wantLen)
			}

			for i, value := range got {
				if value <= 0 {
					t.Fatalf("generateRandomElements(%d): элемент %d равен %d, ожидалось положительное число", tt.size, i, value)
				}
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "максимум в начале", data: []int{100, 2, 3, 4}, want: 100},
		{name: "максимум в конце", data: []int{1, 2, 3, 100}, want: 100},
		{name: "максимум в середине", data: []int{1, 2, 100, 3, 4}, want: 100},
		{name: "одинаковые элементы", data: []int{7, 7, 7}, want: 7},
		{name: "все элементы отрицательные", data: []int{-5, -1, -10}, want: -1},
		{name: "граница int", data: []int{0, int(^uint(0) >> 1)}, want: int(^uint(0) >> 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("maximum(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "один элемент", data: []int{42}, want: 42},
		{name: "меньше числа чанков", data: []int{5, 9, 1}, want: 9},
		{name: "ровно число чанков", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Fatalf("maxChunks(%v) = %d, ожидалось %d", tt.data, got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	sizes := []int{10, 100, 1_000, 10_000, 100_001}

	for _, size := range sizes {
		t.Run(fmt.Sprintf("%d элементов", size), func(t *testing.T) {
			data := generateRandomElements(size)
			want := maximum(data)
			got := maxChunks(data)

			if got != want {
				t.Fatalf("maxChunks для %d элементов = %d, maximum = %d", size, got, want)
			}
		})
	}
}

func TestMaxChunksFindsLastElement(t *testing.T) {
	data := make([]int, 1000)
	for i := range data {
		data[i] = i + 1
	}

	if got := maxChunks(data); got != 1000 {
		t.Fatalf("maxChunks должен учитывать последний элемент: получено %d, ожидалось 1000", got)
	}
}
