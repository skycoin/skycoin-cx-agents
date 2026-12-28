package main

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

// modelStandInTransport answers every request with modelstub, so the agent
// runs with no model, no key and no network.
type modelStandInTransport struct {
	attemptCounter *modelstub.RequestAttemptCounter
}

// RoundTrip answers request as backendstore stub does.
func (transport modelStandInTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	var body []byte
	if request.Body != nil {
		var err error
		body, err = io.ReadAll(request.Body)
		_ = request.Body.Close()
		if err != nil {
			return nil, err
		}
	}
	reply, err := modelstub.ReplyForAttempt(body, transport.attemptCounter.AttemptCountNext("", body))
	if err != nil {
		return nil, err
	}
	if reply.ConnectionDropped {
		return nil, errors.New("the model stand in dropped the connection")
	}
	header := http.Header{"Content-Type": {"application/json"}}
	if reply.RetryAfterText != "" {
		header.Set("Retry-After", reply.RetryAfterText)
	}
	return &http.Response{
		Status:     http.StatusText(reply.Status),
		StatusCode: reply.Status,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     header,
		Body:       io.NopCloser(bytes.NewReader(reply.Body)),
		Request:    request,
	}, nil
}
