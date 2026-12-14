package ratelimit

import (
	"errors"
	"unicode/utf8"
)

func EstimateTokens(contents []string, maxtoken *int) (int, error) {
	//gateway extract the content from the messages before calling the esitmatetokens since without it we would have to import  the message []message struct
	//we have deliberatly not combined all message content into one srting to preserve the count and have them sperately
	totalChar := 0
	for _, content := range contents {
		totalChar += utf8.RuneCountInString(content)
	}

	inputTokens := (totalChar + 3) / 4 //rounding up
	inputTokens += len(contents) * 4   //formatting overhead

	outputTokens := 512 //default

	if maxtoken != nil {
		if *maxtoken <= 0 { //-ve maxtoken= bug someone could exploit to bypass our rate limiter
			return 0, errors.New("max_tokens must be positive")
		}
		outputTokens = *maxtoken
	}

	return inputTokens + outputTokens, nil //total reservedtoken
}
