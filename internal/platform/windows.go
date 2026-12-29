//go:build windows

package platform

import (
	"os"
	"os/exec"

	"golang.org/x/sys/windows"
)

// OpenFileManager opens the specified path in Windows Explorer.
func OpenFileManager(path string) error {
	return exec.Command(explorerExecutable(os.Getenv), path).Start()
}

// OpenFile opens a file in its default application (ShellExecute "open").
func OpenFile(path string) error {
	return shellOpenURL(path)
}

// shellOpenURL opens a URL through the protocol handler. Tests replace it.
// explorer.exe is not used: it treats '?' and '&' in an authorize URL as a
// path and opens a folder instead of the browser.
var shellOpenURL = openWithShell

func openWithShell(rawURL string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(rawURL)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
}

// OpenBrowserURL opens an allowlisted external URL in the default browser.
func OpenBrowserURL(rawURL string) error {
	if err := validateBrowserURL(rawURL); err != nil {
		return err
	}
	return shellOpenURL(rawURL)
}
