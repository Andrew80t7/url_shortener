package shortkey

import (
	"errors"
	"io"
	"regexp"
	"strings"
	"testing"
)

func TestRandomGeneratorProducesBase62Keys(t *testing.T) {
	generator, err := NewRandomGenerator(DefaultLength)
	if err != nil {
		t.Fatalf("NewRandomGenerator() error = %v", err)
	}
	pattern := regexp.MustCompile(`^[a-zA-Z0-9]{8}$`)
	seen := make(map[string]struct{}, 100)
	for range 100 {
		key, err := generator.Generate()
		if err != nil {
			t.Fatalf("Generate() error = %v", err)
		}
		if !pattern.MatchString(key) {
			t.Fatalf("Generate() = %q, want 8 base62 characters", key)
		}
		if _, exists := seen[key]; exists {
			t.Fatalf("duplicate key generated in test: %q", key)
		}
		seen[key] = struct{}{}
	}
}

func TestRandomGeneratorRejectsInvalidLength(t *testing.T) {
	for _, length := range []int{MinLength - 1, MaxLength + 1} {
		if _, err := NewRandomGenerator(length); err == nil {
			t.Fatalf("NewRandomGenerator(%d) error = nil", length)
		}
	}
}

func TestRandomGeneratorRejectsBiasedBytes(t *testing.T) {
	generator := &RandomGenerator{length: MinLength, reader: strings.NewReader(string([]byte{255, 0, 1, 2, 3, 4, 5}))}
	key, err := generator.Generate()
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if key != "abcdef" {
		t.Fatalf("Generate() = %q, want abcdef", key)
	}
}

func TestRandomGeneratorReturnsReaderError(t *testing.T) {
	generator := &RandomGenerator{length: MinLength, reader: failingReader{}}
	if _, err := generator.Generate(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Generate() error = %v, want io.ErrUnexpectedEOF", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
