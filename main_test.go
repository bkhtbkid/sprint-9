package main

import (
	"testing"
)

func TestGenerateRandomElements_Normal(t *testing.T) {
	size := 100
	result := generateRandomElements(size)
	if len(result) != size {
		t.Errorf("ожидали длину %d, получили %d", size, len(result))
	}
}

func TestGenerateRandomElements_Zero(t *testing.T) {
	result := generateRandomElements(0)
	if len(result) != 0 {
		t.Errorf("ожидали пустой слайс, получили длину %d", len(result))
	}
}

func TestGenerateRandomElements_One(t *testing.T) {
	result := generateRandomElements(1)
	if len(result) != 1 {
		t.Errorf("ожидали длину 1, получили %d", len(result))
	}
}

func TestGenerateRandomElements_ValuesPositive(t *testing.T) {
	result := generateRandomElements(1000)
	for i, v := range result {
		if v < 0 {
			t.Errorf("элемент [%d] = %d, ожидали положительное число", i, v)
		}
	}
}

func TestMaximum_Normal(t *testing.T) {
	data := []int{3, 7, 2, 9, 1}
	result := maximum(data)
	if result != 9 {
		t.Errorf("ожидали 9, получили %d", result)
	}
}

func TestMaximum_Empty(t *testing.T) {
	result := maximum([]int{})
	if result != 0 {
		t.Errorf("ожидали 0 для пустого слайса, получили %d", result)
	}
}

func TestMaximum_OneElement(t *testing.T) {
	result := maximum([]int{42})
	if result != 42 {
		t.Errorf("ожидали 42, получили %d", result)
	}
}

func TestMaximum_AllEqual(t *testing.T) {
	data := []int{5, 5, 5, 5}
	result := maximum(data)
	if result != 5 {
		t.Errorf("ожидали 5, получили %d", result)
	}
}

func TestMaximum_MaxAtStart(t *testing.T) {
	data := []int{100, 1, 2, 3}
	result := maximum(data)
	if result != 100 {
		t.Errorf("ожидали 100, получили %d", result)
	}
}

func TestMaximum_MaxAtEnd(t *testing.T) {
	data := []int{1, 2, 3, 100}
	result := maximum(data)
	if result != 100 {
		t.Errorf("ожидали 100, получили %d", result)
	}
}

func TestMaxChunks_Normal(t *testing.T) {
	data := generateRandomElements(10000)
	expected := maximum(data)
	result := maxChunks(data)
	if result != expected {
		t.Errorf("ожидали %d, получили %d", expected, result)
	}
}

func TestMaxChunks_KnownValues(t *testing.T) {
	data := make([]int, 800)
	for i := range data {
		data[i] = i + 1
	}
	result := maxChunks(data)
	if result != 800 {
		t.Errorf("ожидали 800, получили %d", result)
	}
}

func TestMaxChunks_MatchesMaximum(t *testing.T) {
	data := generateRandomElements(100000)
	single := maximum(data)
	chunked := maxChunks(data)
	if single != chunked {
		t.Errorf("результаты не совпадают: maximum=%d, maxChunks=%d", single, chunked)
	}
}
