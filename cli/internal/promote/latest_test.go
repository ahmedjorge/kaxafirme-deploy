package promote

import "testing"

func TestLatestImageNameReplacesVersionsOfAnyLength(t *testing.T) {
	for in, want := range map[string]string{
		"acme/private:app-web-main-v1.0.6":     "acme/private:app-web-main-latest",
		"acme/private:app-web-main-1.0.6":      "acme/private:app-web-main-latest",
		"acme/private:app-web-main-v8.38.85.3": "acme/private:app-web-main-latest",
		"acme/private:app-web-main-v2.1":       "acme/private:app-web-main-latest",
		"acme/private:app-web-main-latest":     "acme/private:app-web-main-latest",
	} {
		if got := LatestImageName(in); got != want {
			t.Errorf("LatestImageName(%q) = %q, want %q", in, got, want)
		}
	}
}
