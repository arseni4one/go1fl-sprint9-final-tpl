package main

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name     string
		size     int
		expected int
	}{
		{"Positive size", 100, 100},
		{"Zero size", 0, 0},
		{"Large size", 10000, 10000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := generateRandomElements(tt.size)

			assert.Equal(t, tt.expected, len(result),
				"The length should match the expected one")

			// Дополнительные проверки для положительных размеров
			if tt.size > 0 {
				assert.NotEmpty(t, result, "Слайс не должен быть пустым")
				assert.IsType(t, []int{}, result, "The slice must not be empty")
			} else {
				assert.Empty(t, result, "For an invalid size, an empty slice should be returned")
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Multiple elements", []int{1, 5, 3, 9, 2}, 9},
		{"All same elements", []int{7, 7, 7, 7}, 7},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maximum(tt.data)

			assert.Equal(t, tt.expected, result,
				"The maximum value should match the expected value")
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name     string
		data     []int
		expected int
	}{
		{"Empty slice", []int{}, 0},
		{"Single element", []int{42}, 42},
		{"Multiple elements", []int{1, 5, 3, 9, 2, 8, 4, 6, 7}, 9},
		{"All same elements", []int{7, 7, 7, 7, 7, 7, 7, 7}, 7},
		{"Less than chunks", []int{1, 2, 3}, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)

			assert.Equal(t, tt.expected, result,
				"Maximum search should give correct results")
		})
	}
}
