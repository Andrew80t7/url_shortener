package shortkey

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
)

const (
	DefaultLength = 8
	MinLength     = 6
	MaxLength     = 10
	alphabet      = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	byteLimit     = 256 - (256 % len(alphabet))
)

// Generator provides replaceable short-key generation.
type Generator interface {
	Generate() (string, error)
}

// RandomGenerator produces uniformly distributed base62 keys using crypto/rand.
type RandomGenerator struct {
	length int
	reader io.Reader
}

func NewRandomGenerator(length int) (*RandomGenerator, error) {
	if length < MinLength || length > MaxLength {
		return nil, fmt.Errorf("short key length must be between %d and %d", MinLength, MaxLength)
	}
	return &RandomGenerator{length: length, reader: rand.Reader}, nil
}

func (generator *RandomGenerator) Generate() (string, error) {
	if generator == nil || generator.reader == nil {
		return "", errors.New("short key generator is not initialized")
	}
	key := make([]byte, generator.length)
	random := []byte{0}
	for index := range key {
		for {
			if _, err := io.ReadFull(generator.reader, random); err != nil {
				return "", fmt.Errorf("read random byte: %w", err)
			}
			if int(random[0]) < byteLimit {
				key[index] = alphabet[int(random[0])%len(alphabet)]
				break
			}
		}
	}
	return string(key), nil
}
