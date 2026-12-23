//go:build !linux && !windows

package platform

func totalRAMMB() (uint64, bool) { return 0, false }
