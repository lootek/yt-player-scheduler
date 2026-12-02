package app

import (
	"testing"
	"time"

	"github.com/lootek/yt-rpi-player/internal/ytdlp"
)

func TestPickCastVideo(t *testing.T) {
	now := time.Date(2026, 12, 3, 6, 27, 0, 0, time.UTC)
	soon := now.Add(3 * time.Minute).Unix()
	later := now.Add(5 * time.Hour).Unix()

	tests := []struct {
		name string
		in   []ytdlp.VideoEntry
		want string
	}{
		{"upcoming soon beats older recordings", []ytdlp.VideoEntry{
			{ID: "vod1", LiveStatus: "was_live"},
			{ID: "up", LiveStatus: "is_upcoming", ReleaseTimestamp: soon},
		}, "up"},
		{"live beats upcoming", []ytdlp.VideoEntry{
			{ID: "up", LiveStatus: "is_upcoming", ReleaseTimestamp: soon},
			{ID: "live", LiveStatus: "is_live"},
		}, "live"},
		{"far-future upcoming ignored", []ytdlp.VideoEntry{
			{ID: "vod1", LiveStatus: "was_live"},
			{ID: "up", LiveStatus: "is_upcoming", ReleaseTimestamp: later},
		}, "vod1"},
		{"upcoming without timestamp ignored", []ytdlp.VideoEntry{
			{ID: "vod1"},
			{ID: "up", LiveStatus: "is_upcoming"},
		}, "vod1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pickCastVideo(tt.in, now).ID; got != tt.want {
				t.Fatalf("picked %q, want %q", got, tt.want)
			}
		})
	}
}
