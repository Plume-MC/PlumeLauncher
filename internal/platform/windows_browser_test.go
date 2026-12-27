//go:build windows

package platform

import "testing"

func TestOpenBrowserURLRejectsBeforeShell(t *testing.T) {
	called := false
	orig := shellOpenURL
	shellOpenURL = func(string) error {
		called = true
		return nil
	}
	t.Cleanup(func() { shellOpenURL = orig })

	if err := OpenBrowserURL("https://example.com/code"); err == nil {
		t.Fatal("expected rejection")
	}
	if called {
		t.Fatal("shell called for a rejected URL")
	}
}

func TestOpenBrowserURLPassesAuthorizeURLIntact(t *testing.T) {
	var got string
	orig := shellOpenURL
	shellOpenURL = func(rawURL string) error {
		got = rawURL
		return nil
	}
	t.Cleanup(func() { shellOpenURL = orig })

	rawURL := "https://login.microsoftonline.com/consumers/oauth2/v2.0/authorize?client_id=x&redirect_uri=http%3A%2F%2Flocalhost%3A1234&response_type=code&state=abc"
	if err := OpenBrowserURL(rawURL); err != nil {
		t.Fatal(err)
	}
	if got != rawURL {
		t.Fatalf("shell got %q, want %q", got, rawURL)
	}
}
