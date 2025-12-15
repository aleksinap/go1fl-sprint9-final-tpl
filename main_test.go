package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want []int
	}{
		{
			name: "size is zero",
			size: 0,
			want: nil,
		},
		{
			name: "positive size",
			size: 100,
			want: make([]int, 100),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)

			if tt.want == nil {
				assert.Nil(t, got)
				return
			}

			require.NotNil(t, got)
			assert.Len(t, got, len(tt.want))
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		s    []int
		want int
	}{
		{"empty slice", []int{}, 0},
		{"nil slice", nil, 0},
		{"normal case", []int{-12, -45, -65, -3, -158, -1024, -43, -54}, -3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, maximum(tt.s))
		})
	}
}

func TestMaxChunks(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "nil slice",
			data: nil,
			want: 0,
		},
		{
			name: "empty slice",
			data: []int{},
			want: 0,
		},
		{
			name: "normal case",
			data: []int{
				162960, 726682, 1017286, 1646775, 825632,
				1434353, 1585563, 953755,
				1674587,
				1102945,
			},
			want: 1674587,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := maxChunks(tt.data)
			assert.Equal(t, tt.want, result)
		})
	}
}
