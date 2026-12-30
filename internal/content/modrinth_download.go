package content

import (
	"context"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ErrIntegrity marks a downloaded file whose hashes do not match the
// metadata that described it.
var ErrIntegrity = errors.New("downloaded file integrity check failed")

// DownloadProgressFunc reports cumulative downloaded bytes.
type DownloadProgressFunc func(done, total int64)

type downloadStatusError struct {
	statusCode int
}

func (e downloadStatusError) Error() string {
	return fmt.Sprintf("download failed with status %d", e.statusCode)
}

// downloadHTTPClient is a client for binary downloads: no total-body
// timeout (large files), generous per-phase timeouts, and the Modrinth
// User-Agent.
func (c *ModrinthClient) downloadHTTPClient() *http.Client {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   20 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		TLSHandshakeTimeout:   20 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
	return &http.Client{
		Timeout:   0,
		Transport: userAgentTransport{base: transport, userAgent: c.userAgent},
	}
}

// isRetryableDownloadErr reports whether a download failure is worth
// retrying: network errors, 429, or 5xx. Integrity mismatches and other
// HTTP statuses fail immediately.
func isRetryableDownloadErr(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) || errors.Is(err, ErrIntegrity) {
		return false
	}
	var statusErr downloadStatusError
	if errors.As(err, &statusErr) {
		return statusErr.statusCode == http.StatusTooManyRequests || statusErr.statusCode >= 500
	}
	return true
}

// DownloadToFile downloads rawURL to destPath through a .part file,
// verifying SHA-512 and SHA-1 against the expected values before the
// atomic commit. Transient failures retry with exponential backoff and
// resume the .part file; integrity failures delete the .part file and
// never retry. The URL must already have been validated by the caller.
func (c *ModrinthClient) DownloadToFile(ctx context.Context, rawURL, destPath, expectedSHA512, expectedSHA1 string, expectedSize int64, progress DownloadProgressFunc) (string, error) {
	if rawURL == "" || destPath == "" || (expectedSHA512 == "" && expectedSHA1 == "") {
		return "", ErrValidation
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return "", err
	}
	partPath := destPath + ".part"

	baseDelay := c.retryDelay
	if baseDelay <= 0 {
		baseDelay = 500 * time.Millisecond
	}
	client := c.downloadHTTPClient()

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			delay := baseDelay * time.Duration(1<<(attempt-1))
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(delay):
			}
		}
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if err := downloadPartOnce(ctx, client, rawURL, partPath, progress, expectedSize); err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			lastErr = err
			if !isRetryableDownloadErr(err) {
				return "", err
			}
			continue
		}

		gotSHA512, gotSHA1, err := hashFileBoth(partPath)
		if err != nil {
			lastErr = err
			continue
		}
		if expectedSHA512 != "" && !strings.EqualFold(gotSHA512, expectedSHA512) {
			os.Remove(partPath)
			return "", fmt.Errorf("%w: sha512 mismatch", ErrIntegrity)
		}
		if expectedSHA1 != "" && !strings.EqualFold(gotSHA1, expectedSHA1) {
			os.Remove(partPath)
			return "", fmt.Errorf("%w: sha1 mismatch", ErrIntegrity)
		}

		if _, err := os.Stat(destPath); err == nil {
			if err := os.Remove(destPath); err != nil {
				return "", err
			}
		}
		if err := os.Rename(partPath, destPath); err != nil {
			return "", err
		}
		return gotSHA1, nil
	}
	if lastErr != nil {
		if errors.Is(lastErr, ErrIntegrity) {
			return "", lastErr
		}
		return "", fmt.Errorf("%w: %s", ErrUpstream, lastErr.Error())
	}
	return "", fmt.Errorf("%w: download failed", ErrUpstream)
}

// downloadPartOnce performs one streaming GET, resuming from an existing
// .part file when the server honors Range. The file stays unverified
// here; DownloadToFile checks its hashes before committing.
func downloadPartOnce(ctx context.Context, client *http.Client, rawURL, partPath string, progress DownloadProgressFunc, total int64) error {
	var offset int64
	if info, err := os.Stat(partPath); err == nil {
		offset = info.Size()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", "bytes="+strconv.FormatInt(offset, 10)+"-")
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		offset = 0
		os.Remove(partPath)
	case http.StatusPartialContent:
		if !strings.HasPrefix(resp.Header.Get("Content-Range"), "bytes "+strconv.FormatInt(offset, 10)+"-") {
			os.Remove(partPath)
			return downloadStatusError{statusCode: resp.StatusCode}
		}
	case http.StatusRequestedRangeNotSatisfiable:
		os.Remove(partPath)
		return downloadStatusError{statusCode: resp.StatusCode}
	default:
		return downloadStatusError{statusCode: resp.StatusCode}
	}

	flags := os.O_CREATE | os.O_WRONLY
	if offset == 0 {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_APPEND
	}
	out, err := os.OpenFile(partPath, flags, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	reader := io.Reader(resp.Body)
	if progress != nil {
		reader = downloadProgressReader{reader: resp.Body, base: offset, total: total, onProgress: progress}
	}
	if _, err := io.Copy(out, reader); err != nil {
		return err
	}
	return out.Close()
}

type downloadProgressReader struct {
	reader     io.Reader
	base       int64
	total      int64
	written    int64
	onProgress DownloadProgressFunc
}

func (r downloadProgressReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if n > 0 {
		r.written += int64(n)
		r.onProgress(r.base+r.written, r.total)
	}
	return n, err
}

type userAgentTransport struct {
	base      http.RoundTripper
	userAgent string
}

func (t userAgentTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	if clone.Header.Get("User-Agent") == "" {
		clone.Header.Set("User-Agent", t.userAgent)
	}
	return t.base.RoundTrip(clone)
}

func hashFileBoth(path string) (string, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", "", err
	}
	defer f.Close()
	h512 := sha512.New()
	h1 := sha1.New()
	if _, err := io.Copy(io.MultiWriter(h512, h1), f); err != nil {
		return "", "", err
	}
	return hex.EncodeToString(h512.Sum(nil)), hex.EncodeToString(h1.Sum(nil)), nil
}

// DownloadBytes GETs a small resource (project icons) with the
// Modrinth User-Agent. The caller validates the URL host first.
func (c *ModrinthClient) DownloadBytes(ctx context.Context, rawURL string, maxBytes int64) ([]byte, error) {
	if rawURL == "" || maxBytes <= 0 {
		return nil, ErrValidation
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	resp, err := c.downloadHTTPClient().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: modrinth status %d", ErrUpstream, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrValidation
	}
	return data, nil
}
