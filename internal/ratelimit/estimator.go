package ratelimit

import (
	"errors"
	"math"
	"unicode/utf8"
)

func EstimateTokens(contents []string, maxTokens int) (int, error) {
	if maxTokens <= 0 {
		return 0, errors.New("max_tokens must be positive")
	}

	totalChar := 0
	for _, content := range contents {
		totalChar += utf8.RuneCountInString(content)
	}

	inputTokens := (totalChar + 3) / 4
	inputTokens += len(contents) * 4

	if maxTokens > math.MaxInt-inputTokens {
		return 0, errors.New("token estimate exceeds integer limit")
	}

	return inputTokens + maxTokens, nil
}
