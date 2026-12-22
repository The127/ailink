package models

import (
	"strings"
	"testing"

	"github.com/The127/go-random"
	"github.com/stretchr/testify/assert"
)

func TestNewCodeIsEasyToReadAndType(t *testing.T) {
	t.Parallel()

	// act
	code := NewCode(random.NewCryptoRandom())

	// assert
	assert.Regexp(t, `^[A-Z2-9]{4}-[A-Z2-9]{4}$`, code)
	assert.NotEqual(t, code, NewCode(random.NewCryptoRandom()))
}

func TestHashCodeForgivesHowItWasTyped(t *testing.T) {
	t.Parallel()

	// arrange
	code := NewCode(random.NewCryptoRandom())

	// act
	typed := HashCode(" " + strings.ToLower(strings.ReplaceAll(code, "-", " ")))

	// assert
	assert.Equal(t, HashCode(code), typed)
}
