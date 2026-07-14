package bunnystorage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Add support for content-header

const userAgent = "go-bunnystorage/0.1.0"

type Region string

const (
	RegionFrankfurt     Region = "storage.bunnycdn.com"
	RegionNewYork       Region = "ny.storage.bunnycdn.com"
	RegionLosAngeles    Region = "la.storage.bunnycdn.com"
	RegionSingapore     Region = "sg.storage.bunnycdn.com"
	RegionSydney        Region = "syd.storage.bunnycdn.com"
	RegionUnitedKingdom Region = "uk.storage.bunnycdn.com"
	RegionStockholm     Region = "se.storage.bunnycdn.com"
	RegionSaoPaulo      Region = "br.storage.bunnycdn.com"
	RegionJohannesburg  Region = "jh.storage.bunnycdn.com"
)

type Option func(*Client)

func WithRegion(region Region) Option {
	return func(c *Client) { c.region = region }
}

func WithChecksum(checksum bool) Option {
	return func(c *Client) { c.Checksum = checksum }
}

func WithContentType(contentType string) Option {
	return func(c *Client) { c.ContentType = contentType }
}

func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) { c.http.Timeout = timeout }
}

type Client struct {
	zone        string
	accessKey   string
	region      Region
	http        *http.Client
	Checksum    bool
	ContentType string
}

func NewClient(zone string, accessKey string, options ...Option) *Client {
	c := &Client{
		zone:        zone,
		accessKey:   accessKey,
		region:      RegionFrankfurt,
		http:        &http.Client{Timeout: 10 * time.Second},
		Checksum:    true,
		ContentType: "application/octet-stream",
	}
	for _, option := range options {
		option(c)
	}
	return c
}

func (c *Client) Zone() string { return c.zone }

func (c *Client) Region() Region { return c.region }

func (c *Client) buildURL(objectPath string) string {
	if objectPath[0] == '/' {
		return fmt.Sprintf("https://%s/%s%s", c.region, c.zone, objectPath)
	} else {
		return fmt.Sprintf("https://%s/%s/%s", c.region, c.zone, objectPath)
	}
}

func (c *Client) setHeaders(req *http.Request) {
	req.Header.Set("AccessKey", c.accessKey)
	req.Header.Set("User-Agent", userAgent)
}

func (c *Client) Delete(ctx context.Context, objectPath string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.buildURL(objectPath), nil)
	if err != nil {
		return false, fmt.Errorf("bunnystorage: building Delete request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return false, fmt.Errorf("bunnystorage: Delete request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	case http.StatusUnauthorized:
		return false, &AuthError{Zone: c.zone}
	default:
		return false, parseError(resp, objectPath)
	}
}

func (c *Client) Describe(ctx context.Context, objectPath string) (StorageObject, error) {
	if objectPath[len(objectPath)-1] == '/' {
		return StorageObject{}, DescribeOnDirectory
	}

	req, err := http.NewRequestWithContext(ctx, "DESCRIBE", c.buildURL(objectPath), nil)
	if err != nil {
		return StorageObject{}, fmt.Errorf("bunnystorage: building Describe request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return StorageObject{}, fmt.Errorf("bunnystorage: Describe request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var obj StorageObject
		err := json.NewDecoder(resp.Body).Decode(&obj)
		if err != nil {
			return StorageObject{}, fmt.Errorf("bunnystorage: decoding Describe response: %w", err)
		}
		return obj, nil
	case http.StatusNotFound:
		return StorageObject{}, ObjectNotFound
	case http.StatusUnauthorized:
		return StorageObject{}, &AuthError{Zone: c.zone}
	default:
		return StorageObject{}, parseError(resp, objectPath)
	}
}

func (c *Client) Get(ctx context.Context, objectPath string) (io.ReadCloser, error) {
	// Test error message from getting dir, nil or []byte{} for return
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.buildURL(objectPath), nil)
	if err != nil {
		return nil, fmt.Errorf("bunnystorage: building Get request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("bunnystorage: Get request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		return resp.Body, nil
	case http.StatusNotFound:
		return nil, ObjectNotFound
	case http.StatusUnauthorized:
		return nil, &AuthError{Zone: c.zone}
	default:
		return nil, parseError(resp, objectPath)
	}
}

func (c *Client) List(ctx context.Context, directory string) ([]StorageObject, error) {
	if directory[len(directory)-1] != '/' {
		return nil, ListOnFile
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.buildURL(directory), nil)
	if err != nil {
		return nil, fmt.Errorf("bunnystorage: building List request: %w", err)
	}
	c.setHeaders(req)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("bunnystorage: List request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		var objs []StorageObject
		err := json.NewDecoder(resp.Body).Decode(&objs)
		if err != nil {
			return nil, fmt.Errorf("bunnystorage: decoding List response: %w", err)
		}
		return objs, nil
	case http.StatusUnauthorized:
		return nil, &AuthError{Zone: c.zone}
	default:
		return nil, parseError(resp, directory)
	}
}

func (c *Client) Put(ctx context.Context, objectPath string, data []byte) error {
	//maybe change to io.reader
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.buildURL(objectPath), bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("bunnystorage: building Put request: %w", err)
	}
	c.setHeaders(req)
	req.Header.Set("Content-Type", c.ContentType)

	if c.Checksum {
		h := sha256.New()
		h.Write(data)
		req.Header.Set("Checksum", strings.ToUpper(hex.EncodeToString(h.Sum(nil))))
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("bunnystorage: Put request failed: %w", err)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusCreated:
		return nil
	case http.StatusUnauthorized:
		return &AuthError{Zone: c.zone}
	default:
		return parseError(resp, objectPath)
	}
}
