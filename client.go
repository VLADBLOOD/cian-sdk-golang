package cian

import (
	"net/http"
	"net/url"
	"time"
)

const (
	Endpoint          = "https://public-api.cian.ru"
	httpClientTimeout = 30 * time.Second
)

// Cian Client
type Cian struct {
	Client  *http.Client
	BaseURL *url.URL
}

// New create new cian sdk client
func New() *Cian {
	u, _ := url.Parse(Endpoint)
	client := &http.Client{
		Transport: http.DefaultTransport,
		Timeout:   httpClientTimeout,
	}

	return &Cian{
		Client:  client,
		BaseURL: u,
	}
}
