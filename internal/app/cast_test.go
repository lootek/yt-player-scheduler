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

func TestVideoID(t *testing.T) {
	for in, want := range map[string]string{
		"GMqDi0udbbE": "GMqDi0udbbE",
		"https://www.youtube.com/live/GMqDi0udbbE?is=4hWUM_dhmBKdS-fb": "GMqDi0udbbE",
		"https://www.youtube.com/watch?v=GMqDi0udbbE&t=5":              "GMqDi0udbbE",
		"https://youtu.be/GMqDi0udbbE?si=x":                            "GMqDi0udbbE",
		"https://www.youtube.com/shorts/GMqDi0udbbE":                   "GMqDi0udbbE",
	} {
		if got := videoID(in); got != want {
			t.Errorf("videoID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFilterTitle(t *testing.T) {
	in := []ytdlp.VideoEntry{{ID: "a", Title: "Msza święta / czwartek"}, {ID: "b", Title: "Roraty / czwartek"}}
	if got := filterTitle(in, "RORATY"); len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("got %+v", got)
	}
	if got := filterTitle(in, ""); len(got) != 2 {
		t.Fatalf("empty filter must keep all, got %+v", got)
	}
}

func TestPickLiveOrSoonNone(t *testing.T) {
	if _, ok := pickLiveOrSoon([]ytdlp.VideoEntry{{ID: "x", LiveStatus: "was_live"}}, time.Now()); ok {
		t.Fatal("a past recording must not count as live")
	}
}

func TestIsLiveStatus(t *testing.T) {
	for s, want := range map[string]bool{"is_live": true, "is_upcoming": true, "post_live": false, "was_live": false, "not_live": false} {
		if got := isLiveStatus(s); got != want {
			t.Errorf("isLiveStatus(%q) = %v, want %v", s, got, want)
		}
	}
}
