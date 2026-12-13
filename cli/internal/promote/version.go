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

// IncrementVersion mirrors increment_version. The number of segments is preserved (v1.2.3 stays 3 segments,
// v1.2.3.4 stays 4). --major, --minor and --patch bump the 1st, 2nd and 3rd segment and zero every segment after
// it; with no flag the LAST segment is bumped (the patch of a 3-segment version, the build counter of a
// 4-segment one). Missing or non-numeric segments count as 0, like shell arithmetic on an empty string.
func IncrementVersion(current string, f VersionFlags) string {
	parts := strings.Split(strings.TrimPrefix(current, "v"), ".")
	count := min(max(len(parts), 3), 4)
	seg := make([]int, count)
	for i := range seg {
		if i < len(parts) {
			seg[i], _ = strconv.Atoi(parts[i])
		}
	}
	zeroAfter := func(i int) {
		for k := i + 1; k < count; k++ {
			seg[k] = 0
		}
	}
	if !f.Major && !f.Minor && !f.Patch {
		seg[count-1]++
	}
	if f.Major {
		seg[0]++
		zeroAfter(0)
	}
	if f.Minor {
		seg[1]++
		if !f.Major {
			zeroAfter(1)
		}
	}
	if f.Patch {
		seg[2]++
		if !f.Major && !f.Minor {
			zeroAfter(2)
		}
	}
	out := "v" + strconv.Itoa(seg[0])
	for _, n := range seg[1:] {
		out += "." + strconv.Itoa(n)
	}
	return out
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
