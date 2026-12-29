package gateway

import (
	"crypto/sha256"
	"net/http"
)

// check eligibility
func (g *Gateway) cacheEligible(r *http.Request, req Request) bool {

	if g.cache == nil {
		return false
	}

	if req.Stream == true { // we are caching only non-streaming responses
		return false
	}

	//custom headers - x cached enabled ?? - Client explicitly opted in
	headerResp := r.Header.Get("X-Cache-Enabled")
	if headerResp != "true" { //could be false or empty
		return false
	}

	return true
}

//if elibile -> retrive a cached response

func (g *Gateway) serveCachedResponse(w http.ResponseWriter, body []byte) bool {
	//generate sha-256 hash of the req body
	key := sha256.Sum256(body)

	//call cache get
	resp, exist := g.cache.Get(key)
	if exist == false {
		w.Header().Set("X-Cache", "MISS")
		return false
	}

	//response header
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Cache", "HIT")
	w.WriteHeader(http.StatusOK)
	w.Write(resp)

	return true

}
