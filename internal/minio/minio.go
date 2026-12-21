// Package minio is a minimal S3 SigV4 client for the Memory bucket:
// versioning check, put/get/delete object. Stdlib only.
package minio

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

type Client struct {
	endpoint, bucket, access, secret, region string
	useSSL                                   bool
	http                                     *http.Client
}

func FromEnv() (*Client, error) {
	endpoint := os.Getenv("MINIO_ENDPOINT")
	if endpoint == "" {
		return nil, nil
	}
	access, err := readFile(os.Getenv("MINIO_ACCESS_KEY_FILE"))
	if err != nil {
		return nil, err
	}
	secret, err := readFile(os.Getenv("MINIO_SECRET_KEY_FILE"))
	if err != nil {
		return nil, err
	}
	bucket := os.Getenv("MINIO_BUCKET")
	if bucket == "" {
		bucket = "memory"
	}
	return &Client{endpoint: endpoint, bucket: bucket, access: access, secret: secret,
		region: "us-east-1", useSSL: os.Getenv("MINIO_USE_SSL") == "true",
		http: &http.Client{Timeout: 30 * time.Second}}, nil
}

func readFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	return strings.TrimSpace(string(b)), err
}

func (c *Client) do(ctx context.Context, method, key, query string, body []byte, headers map[string]string) (*http.Response, error) {
	scheme := "http"
	if c.useSSL {
		scheme = "https"
	}
	path := "/" + c.bucket
	if key != "" {
		path += "/" + key
	}
	u := scheme + "://" + c.endpoint + path
	if query != "" {
		u += "?" + query
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	payloadHash := sha256Hex(body)
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", now.Format("20060102T150405Z"))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.sign(req, now, payloadHash)
	return c.http.Do(req)
}

func sha256Hex(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func canonicalQuery(raw string) string {
	if raw == "" {
		return ""
	}
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return raw
	}
	keys := make([]string, 0, len(vals))
	for k := range vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		ek := sigv4Escape(k)
		vs := vals[k]
		sort.Strings(vs)
		for _, v := range vs {
			parts = append(parts, ek+"="+sigv4Escape(v))
		}
	}
	return strings.Join(parts, "&")
}

func sigv4Escape(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func hmacSHA(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

func (c *Client) sign(req *http.Request, now time.Time, payloadHash string) {
	headers := map[string]string{"host": req.Host}
	if req.Host == "" {
		headers["host"] = req.URL.Host
	}
	for k, vs := range req.Header {
		headers[strings.ToLower(k)] = strings.Join(vs, ",")
	}
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var canonHeaders strings.Builder
	for _, k := range keys {
		canonHeaders.WriteString(k + ":" + strings.TrimSpace(headers[k]) + "\n")
	}
	signed := strings.Join(keys, ";")
	canonURI := req.URL.EscapedPath()
	canon := strings.Join([]string{req.Method, canonURI, canonicalQuery(req.URL.RawQuery),
		canonHeaders.String(), signed, payloadHash}, "\n")
	scope := now.Format("20060102") + "/" + c.region + "/s3/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + now.Format("20060102T150405Z") + "\n" + scope + "\n" + sha256Hex([]byte(canon))
	k := hmacSHA([]byte("AWS4"+c.secret), now.Format("20060102"))
	k = hmacSHA(k, c.region)
	k = hmacSHA(k, "s3")
	k = hmacSHA(k, "aws4_request")
	sig := hex.EncodeToString(hmacSHA(k, toSign))
	req.Header.Set("Authorization", fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		c.access, scope, signed, sig))
}

// CheckVersioning fails unless bucket versioning is Enabled.
func (c *Client) CheckVersioning(ctx context.Context) error {
	resp, err := c.do(ctx, http.MethodGet, "", "versioning", nil, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return fmt.Errorf("minio versioning check: %s", resp.Status)
	}
	if !strings.Contains(string(body), "<Status>Enabled</Status>") {
		return fmt.Errorf("minio bucket %s versioning not enabled", c.bucket)
	}
	return nil
}

// PutObject writes a note version; returns etag and version id.
func (c *Client) PutObject(ctx context.Context, key string, content []byte, source string) (etag, version string, err error) {
	resp, err := c.do(ctx, http.MethodPut, key, "", content, map[string]string{
		"Content-Type":              "text/markdown; charset=utf-8",
		"x-amz-meta-content-sha256": sha256Hex(content),
		"x-amz-meta-source":         source,
	})
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode/100 != 2 {
		return "", "", fmt.Errorf("minio put: %s", resp.Status)
	}
	return resp.Header.Get("ETag"), resp.Header.Get("x-amz-version-id"), nil
}

// GetObject reads current version.
func (c *Client) GetObject(ctx context.Context, key string) ([]byte, string, string, error) {
	return c.GetObjectVersion(ctx, key, "")
}

// GetObjectVersion reads a specific version (current when version is "").
func (c *Client) GetObjectVersion(ctx context.Context, key, version string) ([]byte, string, string, error) {
	query := ""
	if version != "" {
		query = "versionId=" + url.QueryEscape(version)
	}
	resp, err := c.do(ctx, http.MethodGet, key, query, nil, nil)
	if err != nil {
		return nil, "", "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", "", err
	}
	if resp.StatusCode != 200 {
		return nil, "", "", fmt.Errorf("minio get: %s", resp.Status)
	}
	return body, resp.Header.Get("ETag"), resp.Header.Get("x-amz-version-id"), nil
}
