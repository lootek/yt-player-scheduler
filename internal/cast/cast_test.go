package cast

import "testing"

func TestParseState(t *testing.T) {
	got, err := parseState("noise\nstate=PLAYING\n")
	if err != nil || got != "PLAYING" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := parseState("nothing here"); err == nil {
		t.Fatal("want error for missing state")
	}
}

func TestActive(t *testing.T) {
	for state, want := range map[string]bool{"PLAYING": true, "BUFFERING": true, "IDLE": false, "UNKNOWN": false} {
		if Active(state) != want {
			t.Errorf("Active(%q) != %v", state, want)
		}
	}
}

func TestParseStateStop(t *testing.T) {
	for _, s := range []string{"QUIT", "NOT_RUNNING"} {
		if got, err := parseState("state=" + s + "\n"); err != nil || got != s {
			t.Errorf("parseState(%q) = %q, %v", s, got, err)
		}
	}
}
