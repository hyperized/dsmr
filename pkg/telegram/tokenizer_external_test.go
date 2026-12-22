package telegram_test

import (
	"os"
	"strings"
	"testing"

	"github.com/hyperized/dsmr/pkg/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenizerTokens(t *testing.T) {
	tok, err := telegram.NewTokenizer("/ISk5\\2MT382-1000")
	require.NoError(t, err)
	assert.NotEmpty(t, tok.Tokens)
}

func TestTokenizerRaw(t *testing.T) {
	const input = "1-0:1.8.1(123456.789*kWh)"
	tok, err := telegram.NewTokenizer(input)
	require.NoError(t, err)
	assert.Equal(t, input, tok.Raw)
}

func TestTokenizerEmpty(t *testing.T) {
	tok, err := telegram.NewTokenizer("")
	require.NoError(t, err)
	assert.Empty(t, tok.Tokens)
}

func FuzzNewTokenizer(f *testing.F) {
	contents, err := os.ReadFile("../../examples/telegram_v5_0_2.txt")
	require.NoError(f, err)
	for line := range strings.Lines(string(contents)) {
		f.Add(strings.TrimRight(line, "\r\n"))
	}

	f.Fuzz(func(t *testing.T, input string) {
		tok, err := telegram.NewTokenizer(input)
		if err != nil {
			return
		}
		var sb strings.Builder
		for _, token := range tok.Tokens {
			sb.WriteString(token.Value)
		}
		if sb.String() != input {
			t.Fatalf("tokens %q do not reassemble to input %q", sb.String(), input)
		}
	})
}
