package services

import (
	"io"
	"net/http"
	"time"
	beego "github.com/beego/beego/v2/server/web"
)

var httpClient *http.Client

func init() {
	// Initialize HTTP client with timeout and connection pooling
	timeout, _ := beego.AppConfig.Int("http_timeout")
	if timeout == 0 {
		timeout = 30
	}
	
	maxIdleConns, _ := beego.AppConfig.Int("max_idle_conns")
	if maxIdleConns == 0 {
		maxIdleConns = 100
	}
	
	maxIdleConnsPerHost, _ := beego.AppConfig.Int("max_idle_conns_per_host")
	if maxIdleConnsPerHost == 0 {
		maxIdleConnsPerHost = 10
	}
	
	httpClient = &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        maxIdleConns,
			MaxIdleConnsPerHost: maxIdleConnsPerHost,
			IdleConnTimeout:     90 * time.Second,
		},
	}
}

// GetHTTPClient returns the configured HTTP client
func GetHTTPClient() *http.Client {
	return httpClient
}

// MakeHTTPRequest performs an HTTP GET request
func MakeHTTPRequest(url string) ([]byte, error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, io.ErrUnexpectedEOF
	}
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	return body, nil
}
