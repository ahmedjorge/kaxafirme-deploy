package binary

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"runtime/debug"
	"strings"
	"time"

	"kaxafirme/kxf/internal/binary/native"
)

// self identifies the running kxf; the KXF programs of its installers carry this same build.
var self = native.CLIBuild{Version: "dev"}

// SetBuild receives the version and stamp the kxf program was linked with. Without a stamp the
// commit time Go records when it builds from a Git checkout orders builds of one version.
func SetBuild(version, stamp string) {
	self = native.CLIBuild{Version: strings.TrimPrefix(version, "v")}
	if b, ok := native.ParseStamp([]byte(stamp)); ok && b.Version == self.Version {
		self = b
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if t, e := time.Parse(time.RFC3339, s.Value); s.Key == "vcs.time" && e == nil {
				self.Commit = t.Unix()
			}
		}
	}
}

// cliSpecification is cli.json of an installer: the build and the hash of the program that goes
// in as the reduced kxf (the KXF Updater).
func cliSpecification(program []byte) ([]byte, error) {
	sum := sha256.Sum256(program)
	return json.Marshal(native.CarriedCLI{CLIBuild: self, SHA256: hex.EncodeToString(sum[:])})
}

// plainVersion: a version that can go into the linker flags.
func plainVersion(v string) bool {
	return v != "" && len(v) <= 64 && !strings.ContainsFunc(v, func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '.' || r == '-' || r == '+')
	})
}
