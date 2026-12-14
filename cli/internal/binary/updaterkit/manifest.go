// Package updaterkit is the KXF updater: a service that finds the installed KXF applications,
// reads the signed kxf-update.json of their latest GitHub release and installs new versions
// according to the strategy published by the project (not compiled into the binaries).
//
// The files of this package are also compiled, renamed to package main, into the kxf-updater
// program that installers embed; they only use the standard library (and x/sys on Windows).
package updaterkit

import (
	"strconv"
	"strings"
	"time"
)

// ManifestName is the release asset written by `kxf bin release`; ManifestName+".sig" signs it.
const ManifestName = "kxf-update.json"

// Asset is one downloadable file of a release.
type Asset struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

// TargetRelease is the update information of one target.
type TargetRelease struct {
	Policy    string           `json:"policy"`
	Urgency   string           `json:"urgency"`
	Interval  string           `json:"interval,omitempty"`
	Platforms map[string]Asset `json:"platforms"`
}

// Manifest is kxf-update.json.
type Manifest struct {
	Schema     string                   `json:"schema"`
	Project    string                   `json:"project"`
	Version    string                   `json:"version"`
	Tag        string                   `json:"tag"`
	Repository string                   `json:"repository"`
	Published  time.Time                `json:"published"`
	Targets    map[string]TargetRelease `json:"targets"`
}

// Effective is the policy to apply: a critical release is always installed at once.
func Effective(t TargetRelease) string {
	if t.Urgency == "critical" {
		return "auto"
	}
	switch t.Policy {
	case "auto", "auto-later":
		return t.Policy
	}
	return "user-decide"
}

// Interval is how often to check; at least 5 minutes, 6 hours by default.
func Interval(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil || d < 5*time.Minute {
		return 6 * time.Hour
	}
	return d
}

// Newer reports whether version a is newer than b. Numbers are compared field by field
// (v8.38.86.7 > v8.38.86.6); a release without numbers is newer only when different.
func Newer(a, b string) bool {
	na, nb := numbers(a), numbers(b)
	if len(na) == 0 || len(nb) == 0 {
		return strings.TrimPrefix(a, "v") != strings.TrimPrefix(b, "v")
	}
	for i := 0; i < len(na) || i < len(nb); i++ {
		var x, y int
		if i < len(na) {
			x = na[i]
		}
		if i < len(nb) {
			y = nb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func numbers(v string) []int {
	var out []int
	for _, f := range strings.FieldsFunc(v, func(r rune) bool { return r < '0' || r > '9' }) {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}
