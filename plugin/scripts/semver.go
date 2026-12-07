package main

import "strings"

// validVersion reports whether v is a semantic version as Go modules use
// it: vMAJOR.MINOR.PATCH with an optional prerelease and build suffix.
// Pseudo-versions are prereleases, so they are valid too.
func validVersion(v string) bool {
	_, _, _, _, ok := splitVersion(v)
	return ok
}

func splitVersion(v string) (major, minor, patch, pre string, ok bool) {
	if !strings.HasPrefix(v, "v") {
		return
	}
	v = v[1:]
	if i := strings.IndexByte(v, '+'); i >= 0 {
		if i == len(v)-1 {
			return
		}
		v = v[:i]
	}
	if i := strings.IndexByte(v, '-'); i >= 0 {
		pre = v[i+1:]
		v = v[:i]
		if pre == "" {
			return
		}
		for _, id := range strings.Split(pre, ".") {
			if id == "" {
				return
			}
		}
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return
	}
	for _, p := range parts {
		if !isNum(p) || (len(p) > 1 && p[0] == '0') {
			return
		}
	}
	return parts[0], parts[1], parts[2], pre, true
}

func isNum(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func cmpNum(a, b string) int {
	if len(a) != len(b) {
		if len(a) < len(b) {
			return -1
		}
		return 1
	}
	return strings.Compare(a, b)
}

// compareVersions compares two valid versions by semver precedence. Build
// metadata such as +incompatible is ignored, as the go command does.
func compareVersions(a, b string) int {
	amaj, amin, apat, apre, _ := splitVersion(a)
	bmaj, bmin, bpat, bpre, _ := splitVersion(b)
	if c := cmpNum(amaj, bmaj); c != 0 {
		return c
	}
	if c := cmpNum(amin, bmin); c != 0 {
		return c
	}
	if c := cmpNum(apat, bpat); c != 0 {
		return c
	}
	switch {
	case apre == bpre:
		return 0
	case apre == "":
		return 1
	case bpre == "":
		return -1
	}
	as, bs := strings.Split(apre, "."), strings.Split(bpre, ".")
	for i := 0; i < len(as) && i < len(bs); i++ {
		x, y := as[i], bs[i]
		xn, yn := isNum(x), isNum(y)
		switch {
		case xn && yn:
			if c := cmpNum(x, y); c != 0 {
				return c
			}
		case xn:
			return -1
		case yn:
			return 1
		default:
			if c := strings.Compare(x, y); c != 0 {
				return c
			}
		}
	}
	switch {
	case len(as) < len(bs):
		return -1
	case len(as) > len(bs):
		return 1
	}
	return 0
}
