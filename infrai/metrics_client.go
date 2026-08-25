package infrai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const baseURL = "https://api.infrai.cc"

type Client struct {
	key        string
	httpClient *http.Client
}

type Metric struct {
	Type  string            `json:"type"`
	Name  string            `json:"name"`
	Value float64           `json:"value"`
	Tags  map[string]string `json:"tags,omitempty"`
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

func NewFromEnvironment() (*Client, error) {
	key := strings.TrimSpace(os.Getenv("INFRAI_API_KEY"))
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	return &Client{key: key, httpClient: &http.Client{Timeout: 30 * time.Second}}, nil
}

func (c *Client) Report(metric Metric, requestID string) error {
	body, err := json.Marshal(metric)
	if err != nil {
		return fmt.Errorf("encode metric: %w", err)
	}

	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/metrics/report", bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", requestID)

		res, err := c.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("send metric: %w", err)
		}
		response, readErr := readEnvelope(res)
		if readErr != nil {
			return readErr
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 3 {
			time.Sleep(retryDelay(res.Header.Get("Retry-After"), attempt))
			continue
		}
		if !response.OK {
			return fmt.Errorf("infrai metrics.report: %s", response.Error)
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return fmt.Errorf("infrai metrics.report: HTTP %s", res.Status)
		}
		return nil
	}
	return fmt.Errorf("infrai metrics.report: retry limit reached")
}

func readEnvelope(res *http.Response) (envelope, error) {
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return envelope{}, fmt.Errorf("read response: %w", err)
	}
	var response envelope
	if err := json.Unmarshal(raw, &response); err != nil {
		return envelope{}, fmt.Errorf("decode response: %w", err)
	}
	return response, nil
}

func retryDelay(retryAfter string, attempt int) time.Duration {
	if seconds, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	return time.Duration(math.Pow(2, float64(attempt))) * 200 * time.Millisecond
}
