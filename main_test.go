package main

// Пишите тесты в этом файле
import "testing"

func TestGenerateRandomElementsZero(t *testing.T) {
	if arr := generateRandomElements(0); arr != nil {
		t.Errorf("expected nil, got %v", arr)
	}
}

func TestGenerateRandomElementsSize(t *testing.T) {
	arr := generateRandomElements(80)
	if len(arr) != 80 {
		t.Errorf("expected len = 80, got %d", len(arr))
	}
}

func TestMaximum(t *testing.T) {
	cases := []struct {
		name    string
		numbers []int
		want    int
	}{
		{"zero", nil, 0},
		{"one", []int{42}, 42},
		{"positive", []int{1, 5, 3, 9, 2}, 9},
		{"negative", []int{-1, -5, -3}, -1},
	}

	for _, v := range cases {
		max := maximum(v.numbers)
		if max != v.want {
			t.Errorf("For %s: %v expected %d, got %d", v.name, v.numbers, v.want, max)
		}
	}
}
