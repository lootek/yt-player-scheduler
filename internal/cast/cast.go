// Package cast plays a YouTube video on a Chromecast by handing the video ID to
// the device's YouTube app (the device streams from YouTube itself, so yt-dlp
// is not involved). It shells out to a small pychromecast helper.
package cast

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Paths of the helper inside the container image (see Dockerfile).
var (
	pythonBin  = "/opt/cast/bin/python"
	scriptPath = "/app/scripts/cast_youtube.py"
)

// Play starts videoID on the device at host and returns the player state the
// helper observed afterwards (e.g. PLAYING, BUFFERING, IDLE, UNKNOWN).
func Play(ctx context.Context, host, videoID string) (string, error) {
	return run(ctx, "--host", host, "--video-id", videoID)
}

// Status connects to the device and returns its current media player state
// without changing what it is doing.
func Status(ctx context.Context, host string) (string, error) {
	return run(ctx, "--host", host, "--status-only")
}

// Stop quits the YouTube app on the device if it is running (so the screen
// returns to the Chromecast home) and returns "QUIT" or "NOT_RUNNING".
func Stop(ctx context.Context, host string) (string, error) {
	return run(ctx, "--host", host, "--quit")
}

func run(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, pythonBin, append([]string{scriptPath}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("cast helper: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return parseState(stdout.String())
}

// parseState extracts the value of the helper's "state=<STATE>" line.
func parseState(out string) (string, error) {
	for _, line := range strings.Split(out, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "state="); ok && v != "" {
			return v, nil
		}
	}
	return "", fmt.Errorf("cast helper: no state in output %q", strings.TrimSpace(out))
}

// Active reports whether state means the video is on screen or about to be.
func Active(state string) bool {
	return state == "PLAYING" || state == "BUFFERING"
}
