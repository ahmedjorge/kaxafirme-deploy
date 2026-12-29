package binary

import (
	"reflect"
	"testing"
)

func TestPreparationFollowsTheHostSystem(t *testing.T) {
	target := Target{Prepare: [][]string{{"bash", "a.sh"}}, PrepareOS: map[string][][]string{"windows": {{"powershell", "-File", "a.ps1"}}}}
	for host, want := range map[string]string{"linux": "bash", "darwin": "bash", "windows": "powershell"} {
		if got := target.preparation(host)[0][0]; got != want {
			t.Fatalf("%s runs %s, want %s", host, got, want)
		}
	}
	// An empty list means that system needs no preparation.
	target.PrepareOS["darwin"] = [][]string{}
	if got := target.preparation("darwin"); !reflect.DeepEqual(got, [][]string{}) {
		t.Fatalf("darwin runs %v", got)
	}
}
