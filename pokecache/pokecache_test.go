package pokecache

import (
	"testing"
	"time"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		key      string
		expected []byte
	}{
		{
			key:      "hola, chiquita",
			expected: []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		},
		{
			key:      "now here's a story all about how",
			expected: []byte{10, 8, 6, 4, 2, 0},
		},
		{
			key:      "H o la bebe",
			expected: []byte{10, 9, 8, 7, 6, 5, 4, 3, 2, 1},
		},
		{
			key:      "El sus de B El Air",
			expected: []byte{0, 2, 4, 6, 8, 10},
		},
		{
			key:      "Matysito Fl0wBaKno",
			expected: []byte{10},
		},
		{
			key:      "Matysito Fl0wBaKno2",
			expected: []byte{10},
		},
		{
			key:      "Matysito Fl0wBaKno",
			expected: []byte{},
		},
	}
	cache := NewCache(1 * time.Second)

	go func() {
		for _, c := range cases {

			cache.Add(c.key, c.expected)

			actual, _ := cache.Get(c.key)

			if len(c.expected) != len(actual) {
				t.Errorf("Len array: %d; want %d", len(actual), len(c.expected))
				continue
			}
			for i := range actual {
				byte := actual[i]
				expectedByte := c.expected[i]

				if byte != expectedByte {
					t.Errorf("Byte Number %d: %v; want %v", i, byte, expectedByte)
				}

			}
		}
	}()
	time.Sleep(10 * time.Second)
	if len(cache.data) != 0 {
		t.Errorf("Cached values still present: %d; want 0 %v", len(cache.data), cache.data)
	}
}
