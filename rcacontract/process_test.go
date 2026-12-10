package rcacontract

import (
	"strconv"
	"testing"
)

// What FormatProcess writes with a number ParseProcess reads back; every other
// spelling it refuses. Synthetic names only.
func TestTheProcessFormRoundTrips(t *testing.T) {
	for _, c := range []struct {
		name string
		pid  int
		want string
	}{
		{"com.example.camera", 5969, "com.example.camera (pid 5969)"},
		{"", 5969, "pid 5969"},
		{"kworker/4:5 (old)", 12, "kworker/4:5 (old) (pid 12)"},
	} {
		v := FormatProcess(c.name, c.pid)
		if v != c.want {
			t.Errorf("FormatProcess(%q, %d) = %q, want %q", c.name, c.pid, v, c.want)
		}
		name, pid, ok := ParseProcess(v)
		if !ok || name != c.name || pid != strconv.Itoa(c.pid) {
			t.Errorf("ParseProcess(%q) = %q, %q, %t", v, name, pid, ok)
		}
	}
	if v := FormatProcess("com.example.camera", 0); v != "com.example.camera" {
		t.Errorf("a name with no number wrote %q", v)
	}
	for _, v := range []string{"com.example.camera", "com.example.camera (5969)", "5969", "pid", "pid ",
		"pid x1", "pid 12345678", " (pid 5)", "a  (pid 5)", "1234 (pid 5)", "a (pid )", "a (pid 5", "a (pid 5) "} {
		if name, pid, ok := ParseProcess(v); ok {
			t.Errorf("ParseProcess(%q) read %q, %q", v, name, pid)
		}
	}
	var at LocusStep
	at.Value = "pid 5969"
	for _, level := range []string{"process", "component"} {
		if err := at.Level.UnmarshalText([]byte(level)); err != nil {
			t.Fatal(err)
		}
		if _, pid, ok := at.Process(); ok != (level == "process") || ok && pid != "5969" {
			t.Errorf("a %s step read as a process: %t", level, ok)
		}
	}
}
