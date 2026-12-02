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
