package promote

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const defaultVersion = "v1.0.0"

// CurrentVersion reads the project's VERSION file (v1.0.0 when absent), as get_current_version does.
func CurrentVersion(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "VERSION"))
	if err != nil {
		return defaultVersion
	}
	return strings.TrimRight(string(data), "\r\n")
}

// SetVersion writes the VERSION file.
func SetVersion(dir, version string) error {
	return os.WriteFile(filepath.Join(dir, "VERSION"), []byte(version+"\n"), 0o644)
}

// VersionFlags are the increment switches shared by build, publish and stage.
type VersionFlags struct{ Major, Minor, Patch bool }

// ParseVersionFlags mirrors parse_version_flags: --major, --minor, --patch, --bump (major+minor), --full (all three).
// Other arguments are ignored.
func ParseVersionFlags(args []string) VersionFlags {
	var f VersionFlags
	for _, a := range args {
		switch a {
		case "--major":
			f.Major = true
		case "--minor":
			f.Minor = true
		case "--patch":
			f.Patch = true
		case "--bump":
			f.Major, f.Minor = true, true
		case "--full":
			f.Major, f.Minor, f.Patch = true, true, true
		}
	}
	return f
}

// IncrementVersion mirrors increment_version: a major bump resets minor and patch, a minor bump resets patch
// (unless major was bumped too), and the result is always v<major>.<minor>.<patch>. Missing or non-numeric
// parts count as 0, like shell arithmetic on an empty string.
func IncrementVersion(current string, f VersionFlags) string {
	parts := strings.SplitN(strings.TrimPrefix(current, "v"), ".", 4)
	num := func(i int) int {
		if i >= len(parts) {
			return 0
		}
		n, _ := strconv.Atoi(parts[i])
		return n
	}
	major, minor, patch := num(0), num(1), num(2)
	if f.Major {
		major, minor, patch = major+1, 0, 0
	}
	if f.Minor {
		minor++
		if !f.Major {
			patch = 0
		}
	}
	if f.Patch {
		patch++
	}
	return "v" + strconv.Itoa(major) + "." + strconv.Itoa(minor) + "." + strconv.Itoa(patch)
}

// ResolveVersions mirrors resolve_version_flags and returns the from/to versions.
func ResolveVersions(dir, from, to, version string) (string, string, error) {
	switch {
	case version != "":
		return version, version, nil
	case from == "" && to == "":
		v := CurrentVersion(dir)
		return v, v, nil
	case from == "":
		return "", "", errVersionPair("--to-version specified but --from-version is missing")
	case to == "":
		return "", "", errVersionPair("--from-version specified but --to-version is missing")
	}
	return from, to, nil
}

type errVersionPair string

func (e errVersionPair) Error() string {
	return string(e) + "\nWhen specifying one version flag, both --from-version and --to-version must be provided"
}
