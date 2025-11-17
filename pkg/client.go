package pkg

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ghost-gopher/amojo/internal"
)

const RFC2822 = "Mon, 02 Jan 2006 15:04:05 +0000"

type (
	ClientOptions map[string]string
	client        struct {
		internal.Client
		host    string
		options ClientOptions
		timeout time.Duration
	}
)

func NewClient(host string, options ClientOptions, timeout time.Duration) *client {
	cit := &client{
		host:    host,
		options: options,
		timeout: timeout,
	}

	return cit
}

func (c *client) Do(ctx context.Context, secret string, method string, path string, src interface{}) (*http.Response, error) {
	if len(c.options) == 0 {
		return nil, errors.New("no options for headers of client provided")
	}

	clt := http.Client{
		Timeout:   time.Second * c.timeout,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{}},
	}

	domain := fmt.Sprintf("%s%s", c.host, path)

	payload := &bytes.Buffer{}
	if src != nil {
		if b, err := json.Marshal(src); err != nil {
			return nil, errors.New(fmt.Sprintf("unable to marshal target: %s", err.Error()))
		} else {
			payload = bytes.NewBuffer(b)
		}
	}

	rqt, err := http.NewRequestWithContext(ctx, method, domain, payload)
	if err != nil {
		return nil, err
	}

	for key, value := range c.options {
		rqt.Header.Add(key, value)
	}

	date := time.Now().UTC().Format(time.RFC1123Z)
	hash := c.hash(payload.Bytes())
	signature := c.signature(
		secret,
		method,
		hash,
		internal.TypeApplicationJson,
		date,
		path)

	rqt.Header.Add(internal.HeaderKeyDate, date)
	rqt.Header.Add(internal.HeaderKeyContentMD5, hash)
	rqt.Header.Add(internal.HeaderKeySignature, signature)

	fmt.Println(rqt)

	rps, err := clt.Do(rqt)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("unable to make request: %s", err.Error()))
	}

	if rps == nil {
		return nil, errors.New("unknown error")
	}

	return rps, nil
}

func (c *client) signature(secret string, method, sum, content, date, path string) string {
	hash := hmac.New(sha1.New, []byte(secret))
	payload := strings.Join([]string{
		strings.ToUpper(method),
		sum,
		content,
		date,
		path,
	}, "\n")

	fmt.Println(payload)

	hash.Write([]byte(payload))

	return strings.ToLower(hex.EncodeToString(hash.Sum(nil)))
}

func (c *client) hash(payload []byte) string {
	hash := md5.Sum(payload)
	return strings.ToLower(hex.EncodeToString(hash[:]))
}
