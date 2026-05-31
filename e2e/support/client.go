package support

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"time"
)

type HTTPClient struct {
	cfg    *Config
	auth   *AuthManager
	client *http.Client
}

type APIResponse struct {
	StatusCode int
	Body       []byte
	Headers    http.Header
}

func NewHTTPClient(cfg *Config, auth *AuthManager) *HTTPClient {
	return &HTTPClient{
		cfg:  cfg,
		auth: auth,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *HTTPClient) do(method, path string, body interface{}, headers map[string]string) (*APIResponse, error) {
	return c.doWithHeaders(method, path, body, headers)
}

func (c *HTTPClient) doWithHeaders(method, path string, body interface{}, extraHeaders map[string]string) (*APIResponse, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	url := c.cfg.BFFBaseURL + path
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.auth.Token())
	req.Header.Set("Content-Type", "application/json")

	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	for k, v := range extraHeaders {
		req.Header.Set(k, v)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return &APIResponse{
		StatusCode: resp.StatusCode,
		Body:       respBody,
		Headers:    resp.Header,
	}, nil
}

func (c *HTTPClient) RequestWithHeaders(method, path string, body interface{}, headers map[string]string) (*APIResponse, error) {
	parsed, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse path %q: %w", path, err)
	}
	if parsed.RawQuery != "" {
		reencoded := url.Values{}
		for key, vals := range parsed.Query() {
			for _, v := range vals {
				reencoded.Add(key, v)
			}
		}
		parsed.RawQuery = reencoded.Encode()
	}
	return c.doWithHeaders(method, parsed.String(), body, headers)
}

func (c *HTTPClient) Get(path string) (*APIResponse, error) {
	return c.do(http.MethodGet, path, nil, nil)
}

func (c *HTTPClient) Post(path string, body interface{}) (*APIResponse, error) {
	return c.do(http.MethodPost, path, body, nil)
}

func (c *HTTPClient) Put(path string, body interface{}) (*APIResponse, error) {
	return c.do(http.MethodPut, path, body, nil)
}

func (c *HTTPClient) Delete(path string) (*APIResponse, error) {
	return c.do(http.MethodDelete, path, nil, nil)
}

func (c *HTTPClient) Request(method, path string, body interface{}, headers ...map[string]string) (*APIResponse, error) {
	parsed, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("failed to parse path %q: %w", path, err)
	}
	if parsed.RawQuery != "" {
		reencoded := url.Values{}
		for key, vals := range parsed.Query() {
			for _, v := range vals {
				reencoded.Add(key, v)
			}
		}
		parsed.RawQuery = reencoded.Encode()
	}
	extraHeaders := map[string]string{}
	if len(headers) > 0 {
		extraHeaders = headers[0]
	}
	return c.do(method, parsed.String(), body, extraHeaders)
}

func (r *APIResponse) JSON(target interface{}) error {
	return json.Unmarshal(r.Body, target)
}

func (r *APIResponse) String() string {
	return string(r.Body)
}

func (c *HTTPClient) UserID() string {
	return c.auth.UserID()
}

func (c *HTTPClient) UserID2() string {
	return c.auth.UserID2()
}

func (c *HTTPClient) RequestAsUser2(method, path string, body interface{}) (*APIResponse, error) {
	return c.doWithToken(method, path, body, c.auth.Token2())
}

func (c *HTTPClient) UploadMultipart(path, fieldName, fileName, contentType string, content []byte) (*APIResponse, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, fieldName, fileName))
	partHeader.Set("Content-Type", contentType)
	part, err := writer.CreatePart(partHeader)
	if err != nil {
		return nil, fmt.Errorf("failed to create multipart part: %w", err)
	}
	if _, err := part.Write(content); err != nil {
		return nil, fmt.Errorf("failed to write multipart content: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, c.cfg.BFFBaseURL+path, &body)
	if err != nil {
		return nil, fmt.Errorf("failed to create multipart request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.auth.Token())
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("multipart request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read multipart response body: %w", err)
	}
	return &APIResponse{StatusCode: resp.StatusCode, Body: respBody, Headers: resp.Header}, nil
}

func (c *HTTPClient) doWithToken(method, path string, body interface{}, token string) (*APIResponse, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	url := c.cfg.BFFBaseURL + path
	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return &APIResponse{
		StatusCode: resp.StatusCode,
		Body:       respBody,
		Headers:    resp.Header,
	}, nil
}
