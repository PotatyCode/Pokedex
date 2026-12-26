package pokecache

import (
	"testing"
	"time"
)

func TestGetCache(t *testing.T) {
	cache := NewCache(5 * time.Minute)
	cache.Add("pokemon", []byte("pikachu"))
	cases := []struct {
		name           string
		key            string
		expectedValue  []byte
		expectedExists bool
	}{
		{
			name:           "existing key",
			key:            "pokemon",
			expectedValue:  []byte("pikachu"),
			expectedExists: true,
		},
		{
			name:           "non-existing key",
			key:            "missing",
			expectedValue:  nil,
			expectedExists: false,
		},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, exists := cache.Get(c.key)

			if exists != c.expectedExists {
				t.Errorf("expected %t, got %t", c.expectedExists, exists)
			}

			if len(c.expectedValue) != len(actual) {
				t.Errorf("Test %d: expected %s, got %s", i+1, c.expectedValue, actual)
			}
		})
	}
}
