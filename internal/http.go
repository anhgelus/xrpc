package internal

import "net/http"

// RoundTripperFunc is an adapter that allows using functions as [http.RoundTripper] working like [http.HandlerFunc].
type RoundTripperFunc func(*http.Request) (*http.Response, error)

func (fn RoundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}
