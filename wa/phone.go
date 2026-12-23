package main

import "strings"

func normalizePhone(raw string) (string, bool) {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	switch {
	case strings.HasPrefix(d, "00"):
		d = d[2:]
	case strings.HasPrefix(d, "0"):
		d = "62" + d[1:]
	case strings.HasPrefix(d, "8"):
		d = "62" + d
	}
	if len(d) < 10 || len(d) > 15 || d[0] == '0' {
		return "", false
	}
	return d, true
}

const groupSuffix = "@g.us"

func normalizeGroup(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if !strings.HasSuffix(s, groupSuffix) {
		return "", false
	}
	id := strings.TrimSuffix(s, groupSuffix)
	if len(id) < 10 || len(id) > 40 {
		return "", false
	}
	for _, r := range id {
		if (r < '0' || r > '9') && r != '-' {
			return "", false
		}
	}
	return id + groupSuffix, true
}

func normalizeTarget(raw string) (target string, isGroup bool, ok bool) {
	if strings.Contains(raw, "@") {
		g, ok := normalizeGroup(raw)
		return g, ok, ok
	}
	p, ok := normalizePhone(raw)
	return p, false, ok
}

func isGroupTarget(t string) bool { return strings.HasSuffix(t, groupSuffix) }

func maskPhone(raw string) string {
	if g, ok := normalizeGroup(raw); ok {
		id := strings.TrimSuffix(g, groupSuffix)
		return "grup…" + id[len(id)-4:]
	}
	d, ok := normalizePhone(raw)
	if !ok {
		d = raw
	}
	if len(d) <= 7 {
		return strings.Repeat("*", len(d))
	}
	return d[:4] + strings.Repeat("*", len(d)-7) + d[len(d)-3:]
}
