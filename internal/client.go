package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const (
	HeaderKeyContentType string = "Content-Type"
	HeaderKeyAccept      string = "Accept"
	HeaderKeyUserAgent   string = "User-Agent"
	HeaderKeyDate        string = "Date"
	HeaderKeyContentMD5  string = "Content-MD5"
	HeaderKeySignature   string = "X-Signature"

	TypeApplicationJson string = "application/json"
)

type Client interface {
	Do(ctx context.Context, secret string, method string, path string, src interface{}) (*http.Response, error)
}

type ResponsePayload[S any] struct {
	Status int `json:"-"`
	Result *S  `json:"result"`
}

func NewResponsePayload[S any]() *ResponsePayload[S] {
	var zero S
	return &ResponsePayload[S]{
		Result: &zero,
	}
}

func Request[S any](ctx context.Context, c Client, secret, method, path string, src any) (*ResponsePayload[S], error) {
	rsp, err := c.Do(ctx, secret, method, path, src)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()

	payload := NewResponsePayload[S]()
	payload.Status = rsp.StatusCode

	fmt.Println(payload.Status)

	if rsp.StatusCode != http.StatusOK {
		b := bytes.Buffer{}
		_, _ = b.ReadFrom(rsp.Body)
		fmt.Println(b.String())
		return nil, fmt.Errorf("unexpected status code: %d", rsp.StatusCode)
	}
	if err := json.NewDecoder(rsp.Body).Decode(payload.Result); err != nil {
		return nil, err
	}
	return payload, nil
}
