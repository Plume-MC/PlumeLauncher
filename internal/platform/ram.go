package platform

// RAM caps mirror app-rust: never offer more RAM than the machine has,
// capped at 64 GB, with a 16 GB fallback when detection fails (A-7).
const (
	MaxRAMCapMB      uint64 = 65536
	FallbackRAMCapMB uint64 = 16384
	minPlausibleMB   uint64 = 1024
)

// RAMCapFor derives the offerable RAM cap from a detected total.
func RAMCapFor(totalMB uint64, ok bool) uint64 {
	if ok && totalMB >= minPlausibleMB {
		if totalMB > MaxRAMCapMB {
			return MaxRAMCapMB
		}
		return totalMB
	}
	return FallbackRAMCapMB
}

// TotalRAMMB returns total physical RAM in MB, or (0, false) when the OS
// probe yields nothing.
func TotalRAMMB() (uint64, bool) { return totalRAMMB() }

// RAMCapMB is the cap a RAM slider may offer on this machine.
func RAMCapMB() uint64 {
	total, ok := totalRAMMB()
	return RAMCapFor(total, ok)
}
