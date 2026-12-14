//Upstream HTTP communication

package gateway

import (
	"bytes"
	"net/http"
)

var client = &http.Client{}

func forwardRequest(
	r *http.Request, body []byte, workerURL string,
) (*http.Response, error) {

	req, err := http.NewRequestWithContext(
		r.Context(),
		r.Method,
		workerURL+"/v1/chat/completions",
		bytes.NewReader(body),
	)

	if err != nil {
		return nil, err
	}

	req.Header = r.Header.Clone()
	removeHopHeaders(req.Header)

	return client.Do(req)
}
