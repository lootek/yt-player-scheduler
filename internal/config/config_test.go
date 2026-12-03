package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func load(t *testing.T, yaml string) (Config, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(p)
}

func TestOutputDefaultsToMPD(t *testing.T) {
	cfg, err := load(t, "jobs:\n  - name: a\n    cron: \"* * * * *\"\n    keywords: [x]\n")
	if err != nil {
		t.Fatal(err)
	}
	if got := cfg.Jobs[0].Output; got != OutputMPD {
		t.Fatalf("Output = %q, want %q", got, OutputMPD)
	}
}

func TestOutputChromecastNeedsHost(t *testing.T) {
	job := "jobs:\n  - name: a\n    cron: \"* * * * *\"\n    keywords: [x]\n    output: chromecast\n"
	if _, err := load(t, job); err == nil || !strings.Contains(err.Error(), "global.chromecast.host") {
		t.Fatalf("want host error, got %v", err)
	}
	cfg, err := load(t, "global:\n  chromecast:\n    host: 10.0.0.2\n"+job)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Jobs[0].Output != OutputChromecast {
		t.Fatalf("Output = %q", cfg.Jobs[0].Output)
	}
}

func TestOutputRejectsUnknown(t *testing.T) {
	_, err := load(t, "jobs:\n  - name: a\n    cron: \"* * * * *\"\n    keywords: [x]\n    output: speaker\n")
	if err == nil || !strings.Contains(err.Error(), "invalid output") {
		t.Fatalf("want invalid output error, got %v", err)
	}
}

func TestCastOptionsNeedChromecast(t *testing.T) {
	_, err := load(t, "jobs:\n  - name: a\n    cron: \"* * * * *\"\n    keywords: [x]\n    channel: \"@c\"\n")
	if err == nil || !strings.Contains(err.Error(), "need output: chromecast") {
		t.Fatalf("want chromecast-only error, got %v", err)
	}
}

func TestChromecastJobNeedsATarget(t *testing.T) {
	_, err := load(t, "global:\n  chromecast:\n    host: 10.0.0.2\njobs:\n  - name: a\n    cron: \"* * * * *\"\n    output: chromecast\n")
	if err == nil || !strings.Contains(err.Error(), "needs video, channel or keywords") {
		t.Fatalf("want target error, got %v", err)
	}
	if _, err := load(t, "global:\n  chromecast:\n    host: 10.0.0.2\njobs:\n  - name: a\n    cron: \"* * * * *\"\n    output: chromecast\n    video: GMqDi0udbbE\n"); err != nil {
		t.Fatal(err)
	}
}

func TestStopAfterValidation(t *testing.T) {
	base := "global:\n  chromecast:\n    host: 10.0.0.2\njobs:\n  - name: a\n    cron: \"* * * * *\"\n    output: chromecast\n    video: x\n    stop_after: "
	if _, err := load(t, base+"45m\n"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"soon", "-5m", "0s"} {
		if _, err := load(t, base+bad+"\n"); err == nil || !strings.Contains(err.Error(), "invalid stop_after") {
			t.Errorf("stop_after %q: want error, got %v", bad, err)
		}
	}
	_, err := load(t, "jobs:\n  - name: a\n    cron: \"* * * * *\"\n    keywords: [x]\n    stop_after: 45m\n")
	if err == nil || !strings.Contains(err.Error(), "need output: chromecast") {
		t.Fatalf("mpd job with stop_after: want error, got %v", err)
	}
}
