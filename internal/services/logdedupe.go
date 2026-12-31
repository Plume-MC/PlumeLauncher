package services

import "strings"

// logDeduper drops lines repeated inside a short window so a game mod that
// prints the same stack trace every frame cannot flood the console or rotate
// launcher logs. The game's own latest.log keeps every line.
type logDeduper struct {
	window int
	seen   map[string]struct{}
	ring   []string
}

func newLogDeduper(window int) *logDeduper {
	if window < 1 {
		window = 1
	}
	return &logDeduper{
		window: window,
		seen:   make(map[string]struct{}, window),
		ring:   make([]string, 0, window),
	}
}

func (d *logDeduper) allow(line string) bool {
	key := logDedupeKey(line)
	if _, ok := d.seen[key]; ok {
		return false
	}
	if len(d.ring) == d.window {
		delete(d.seen, d.ring[0])
		copy(d.ring, d.ring[1:])
		d.ring = d.ring[:len(d.ring)-1]
	}
	d.ring = append(d.ring, key)
	d.seen[key] = struct{}{}
	return true
}

func logDedupeKey(line string) string {
	s := stripANSI(line)
	if strings.HasPrefix(s, "[") {
		if end := strings.Index(s, "] "); end > 1 && end < 48 {
			s = s[end+2:]
		}
	}
	return s
}

func stripANSI(s string) string {
	if !strings.ContainsRune(s, '\x1b') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\x1b' {
			b.WriteByte(s[i])
			continue
		}
		if i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && (s[i] < '@' || s[i] > '~') {
				i++
			}
		}
	}
	return b.String()
}
