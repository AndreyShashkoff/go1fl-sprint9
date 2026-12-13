package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "нулевой размер", size: 0, wantLen: 0},
		{name: "отрицательный размер", size: -10, wantLen: 0},
		{name: "1 элемент", size: 1, wantLen: 1},
		{name: "100 элементов", size: 100, wantLen: 100},
		{name: "1000 элементов", size: 1000, wantLen: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if len(got) != tt.wantLen {
				t.Fatalf("получена длина %d, ожидалась %d", len(got), tt.wantLen)
			}

			if got == nil {
				t.Fatal("получен nil-слайс, ожидался пустой слайс")
			}

			for i, value := range got {
				if value < 0 {
					t.Fatalf("элемент с индексом %d отрицательный: %d", i, value)
				}
			}
		})
	}
}

func TestGenerateRandomElementsVariety(t *testing.T) {
	numbers := generateRandomElements(1000)

	allEqual := true
	for _, value := range numbers[1:] {
		if value != numbers[0] {
			allEqual = false
			break
		}
	}

	if allEqual {
		t.Fatalf("все %d элементов оказались равны %d", len(numbers), numbers[0])
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{name: "nil-слайс", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "1 элемент", data: []int{42}, want: 42},
		{name: "2 элемента", data: []int{9, 2}, want: 9},
		{name: "максимум в середине", data: []int{1, 5, 3}, want: 5},
		{name: "по возрастанию", data: []int{1, 2, 3, 4}, want: 4},
		{name: "по убыванию", data: []int{4, 3, 2, 1}, want: 4},
		{name: "элементы разных знаков", data: []int{-1, -2, 3, 4, -5, 6, 7, -8}, want: 7},
		{name: "все элементы равны", data: []int{7, 7, 7, 7}, want: 7},
		{name: "отрицательные числа", data: []int{-5, -1, -9}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Fatalf("получен максимум %d, ожидался %d", got, tt.want)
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
		{name: "nil-слайс", data: nil, want: 0},
		{name: "пустой слайс", data: []int{}, want: 0},
		{name: "1 элемент", data: []int{42}, want: 42},
		{name: "7 элементов", data: []int{1, 2, 3, 4, 5, 6, 7}, want: 7},
		{name: "8 элементов", data: []int{1, 2, 3, 4, 5, 6, 7, 8}, want: 8},
		{name: "9 элементов", data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9}, want: 9},
		{name: "элементы разных знаков", data: []int{-1, -2, 3, 4, -5, 6, 7, -8}, want: 7},
		{name: "все элементы равны", data: []int{5, 5, 5, 5, 5, 5, 5, 5, 5}, want: 5},
		{name: "отрицательные числа", data: []int{-3, -8, -1, -2, -7, -4, -6, -5, -9}, want: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxChunks(tt.data); got != tt.want {
				t.Fatalf("получен максимум %d, ожидался %d", got, tt.want)
			}
		})
	}
}

func TestMaxChunksMatchesMaximum(t *testing.T) {
	for _, size := range []int{0, 1, 7, 8, 9, 15, 16, 17, 31, 100, 999, 1000} {
		data := generateRandomElements(size)

		got := maxChunks(data)
		want := maximum(data)

		if got != want {
			t.Fatalf("для длины %d метод в %d потоков дал %d, однопоточный — %d", len(data), CHUNKS, got, want)
		}
	}
}

func TestMaxChunksAllLengths(t *testing.T) {
	for size := 0; size <= 200; size++ {
		data := generateRandomElements(size)

		if got, want := maxChunks(data), maximum(data); got != want {
			t.Fatalf("для длины %d метод в %d потоков дал %d, однопоточный — %d", size, CHUNKS, got, want)
		}
	}
}

var benchSink int

func BenchmarkMaximum(b *testing.B) {
	data := generateRandomElements(SIZE)
	b.ReportAllocs()

	var result int
	for b.Loop() {
		result = maximum(data)
	}

	benchSink = result
}

func BenchmarkMaxChunks(b *testing.B) {
	data := generateRandomElements(SIZE)
	b.ReportAllocs()

	var result int
	for b.Loop() {
		result = maxChunks(data)
	}

	benchSink = result
}
