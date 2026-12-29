package content

import (
	"context"
	"crypto/sha1"
	"crypto/sha512"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"plumelauncher/internal/downloader"
)

// ErrIntegrity marks a downloaded file whose hashes do not match the
// metadata that described it.
var ErrIntegrity = errors.New("downloaded file integrity check failed")

// DownloadProgressFunc reports cumulative downloaded bytes.
type DownloadProgressFunc func(done, total int64)

// DownloadToFile downloads rawURL to destPath through a .part file,
// verifying SHA-512 and SHA-1 against the expected values before the
// atomic commit. Transient failures retry (resuming the .part file);
// integrity failures delete the .part file. The URL must already have
// been validated by the caller (security.ValidateArtifactURL).
func (c *ModrinthClient) DownloadToFile(ctx context.Context, rawURL, destPath, expectedSHA512, expectedSHA1 string, expectedSize int64, progress DownloadProgressFunc) (string, error) {
	if rawURL == "" || destPath == "" || (expectedSHA512 == "" && expectedSHA1 == "") {
		return "", ErrValidation
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return "", err
	}
	partPath := destPath + ".part"

	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		onProgress := func(done int64) {
			if progress != nil {
				progress(done, expectedSize)
			}
		}
		if _, err := downloader.DownloadWithResumeProgress(ctx, c.downloadHTTPClient(), rawURL, partPath, onProgress); err != nil {
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			lastErr = err
			continue
		}

		gotSHA512, gotSHA1, err := hashFileBoth(partPath)
		if err != nil {
			lastErr = err
			continue
		}
		if expectedSHA512 != "" && gotSHA512 != expectedSHA512 {
			os.Remove(partPath)
			return "", fmt.Errorf("%w: sha512 mismatch", ErrIntegrity)
		}
		if expectedSHA1 != "" && gotSHA1 != expectedSHA1 {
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
		return "", fmt.Errorf("%w: %v", ErrUpstream, lastErr)
	}
	return "", fmt.Errorf("%w: download failed", ErrUpstream)
}

// downloadHTTPClient returns the client with a transport that stamps
// the Modrinth User-Agent, which the shared downloader does not set.
func (c *ModrinthClient) downloadHTTPClient() *http.Client {
	client := *c.httpClient
	base := client.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	client.Transport = userAgentTransport{base: base, userAgent: c.userAgent}
	return &client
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
