package cian

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
)

var (
	ErrUnexpectedResponse  = errors.New("unexpected Response")
	ErrBadRequest          = errors.New("400 bad Request")
	ErrUnauthorized        = errors.New("401 unauthorized")
	ErrTooManyRequests     = errors.New("429 too Many Requests")
	ErrInternalServerError = errors.New("500 internal Server Error")
)

// BaseResponse base response model
type BaseResponse struct {
	OperationID string          `json:"operationId"`
	Result      json.RawMessage `json:"result"`
}

// request preform http request
func (c Cian) request(
	ctx context.Context,
	token,
	method,
	uri string,
	params map[string]string,
	data any) (*BaseResponse, error) {
	u := *c.BaseURL

	// join base url with extra path
	u.Path = path.Join(c.BaseURL.Path, uri)

	// set query params
	p := url.Values{}
	for key, param := range params {
		p.Add(key, param)
	}
	u.RawQuery = p.Encode()

	marshaledBody, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	requestBody := bytes.NewBuffer(marshaledBody)
	req, err := http.NewRequestWithContext(ctx, method, u.String(), requestBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := c.Client.Do(req)
	if err != nil || res == nil {
		return nil, err
	}

	defer res.Body.Close()

	responseBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	switch res.StatusCode {
	case http.StatusOK:
		_res := &BaseResponse{}
		if err := json.Unmarshal(responseBody, _res); err != nil {
			return nil, fmt.Errorf("could not decode response JSON, %s: %w", string(responseBody), err)
		}

		return _res, nil
	case http.StatusBadRequest: // Status code 400
		return nil, ErrBadRequest
	case http.StatusUnauthorized: // Status code 401
		return nil, ErrUnauthorized
	case http.StatusTooManyRequests: // Status code 429
		return nil, ErrTooManyRequests
	case http.StatusInternalServerError: // Status code 500
		return nil, ErrInternalServerError
	default:
		_res := &BaseResponse{}
		if err := json.Unmarshal(responseBody, _res); err != nil {
			return nil, fmt.Errorf("could not decode response JSON, %s: %w", string(responseBody), err)
		}

		return _res, ErrUnexpectedResponse
	}
}

// get do get request
func (c Cian) get(ctx context.Context, token, uri string, params map[string]string) (*BaseResponse, error) {
	return c.request(ctx, token, "GET", uri, params, nil)
}

// post do post request
// func (c Cian) post(ctx context.Context,token, uri string, data any) (*BaseResponse, error) {
// 	return c.request(ctx,token, "POST", uri, nil, data)
// }
