package gateway

import (
	"encoding/json"
	"errors"
)

type Usage struct {
	TotalTokens *int `json:"total_tokens"`
}

type CompletionResponse struct {
	Usage *Usage `json:"usage"`
}

func extractUsage(body []byte) (int, error) {
	var response CompletionResponse

	if err := json.Unmarshal(body, &response); err != nil {
		return 0, err
	}

	if response.Usage == nil ||
		response.Usage.TotalTokens == nil {
		return 0, errors.New("token usage missing")
	}

	if *response.Usage.TotalTokens < 0 {
		return 0, errors.New("invalid token usage")
	}

	return *response.Usage.TotalTokens, nil
}
