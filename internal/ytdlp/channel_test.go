package ytdlp

import "testing"

func TestChannelStreamsURL(t *testing.T) {
	for in, want := range map[string]string{
		"@DominikanieLublinYT":                        "https://www.youtube.com/@DominikanieLublinYT/streams",
		"UCeUwjPt4VxhNI0ULHLZ54BQ":                    "https://www.youtube.com/channel/UCeUwjPt4VxhNI0ULHLZ54BQ/streams",
		"https://www.youtube.com/@X/":                 "https://www.youtube.com/@X/streams",
		"https://www.youtube.com/@X/live":             "https://www.youtube.com/@X/streams",
		"https://www.youtube.com/channel/UC1/streams": "https://www.youtube.com/channel/UC1/streams",
	} {
		if got := ChannelStreamsURL(in); got != want {
			t.Errorf("ChannelStreamsURL(%q) = %q, want %q", in, got, want)
		}
	}
}
