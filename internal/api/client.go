package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/spf13/viper"
)

const defaultHTTPTimeout = 30 * time.Second

type Client struct {
	baseURL    string
	httpClient *http.Client
	headers    map[string]string
}

func NewClient() *Client {
	return &Client{
		baseURL:    viper.GetString("APP_URL"),
		httpClient: &http.Client{Timeout: defaultHTTPTimeout},
		headers:    make(map[string]string),
	}
}

func (c *Client) SetHeader(key, value string) {
	c.headers[key] = value
}

func (c *Client) Post(endpoint string, payload any) ([]byte, error) {
	return c.request("POST", endpoint, payload)
}

func (c *Client) Get(endpoint string) ([]byte, error) {
	return c.request("GET", endpoint, nil)
}

func (c *Client) Put(endpoint string, payload any) ([]byte, error) {
	return c.request("PUT", endpoint, payload)
}

func (c *Client) Delete(endpoint string) ([]byte, error) {
	return c.request("DELETE", endpoint, nil)
}

func (c *Client) request(method, endpoint string, payload any) ([]byte, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, endpoint)

	var body io.Reader
	if payload != nil {
		jsonData, err := json.Marshal(payload)
		if err != nil {
			return nil, &MarshalError{Err: err}
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, &ConnectionError{URL: url, Err: err}
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	for key, value := range c.headers {
		req.Header.Set(key, value)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, &ConnectionError{URL: url, Err: err}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &ConnectionError{URL: url, Err: err}
	}

	if resp.StatusCode == 422 {
		var valErr ValidationError
		if err := json.Unmarshal(respBody, &valErr); err == nil {
			return respBody, &valErr
		}
	}

	if resp.StatusCode >= 400 {
		var apiErr APIError
		json.Unmarshal(respBody, &apiErr)
		apiErr.StatusCode = resp.StatusCode
		apiErr.Endpoint = endpoint
		return respBody, &apiErr
	}

	return respBody, nil
}
