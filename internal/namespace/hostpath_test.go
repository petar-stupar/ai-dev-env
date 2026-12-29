package namespace

import "testing"

func TestHostWithinOS(t *testing.T) {
	tests := []struct {
		p, dir, goos string
		want         bool
	}{
		{"/Users/me/.config/aide", "/Users/me", "darwin", true},
		{"/Users/me", "/Users/me", "darwin", true},
		{"/Users/meow", "/Users/me", "darwin", false},
		{"/Users/Me/x", "/Users/me", "linux", false},
		{"/anything", "/", "linux", true},
		{`C:\Users\me\.config\aide`, `C:\Users\me`, "windows", true},
		{`c:\users\ME\.config\aide`, `C:\Users\me`, "windows", true},
		{`C:\Users\meow`, `C:\Users\me`, "windows", false},
		{`C:\Users\me\x`, `C:\`, "windows", true},
		{`C:/Users/me/x`, `C:\Users\me`, "windows", true},
		{`D:\src`, `C:\`, "windows", false},
	}
	for _, tc := range tests {
		if got := hostWithinOS(tc.p, tc.dir, tc.goos); got != tc.want {
			t.Errorf("hostWithinOS(%q, %q, %s) = %v, want %v", tc.p, tc.dir, tc.goos, got, tc.want)
		}
	}
}
