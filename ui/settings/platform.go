package settings

import "runtime"

func platformLabel() string {
	switch runtime.GOOS {
	case "windows":
		return "Windows " + runtime.GOARCH
	case "linux":
		return "Linux " + runtime.GOARCH
	}
	return runtime.GOOS + " " + runtime.GOARCH
}
