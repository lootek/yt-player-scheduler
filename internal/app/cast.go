package app

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lootek/yt-rpi-player/internal/cast"
	"github.com/lootek/yt-rpi-player/internal/config"
	"github.com/lootek/yt-rpi-player/internal/query"
	"github.com/lootek/yt-rpi-player/internal/ytdlp"
)

const (
	// upcomingWindow is how far ahead of its scheduled start an upcoming
	// live/premiere is still considered "today's broadcast".
	upcomingWindow = 45 * time.Minute
	// startGrace is how long after the scheduled start we wait before checking
	// that the device really started playing.
	startGrace = 45 * time.Second
	// recastMargin is the time that must remain before the job deadline for the
	// wait-and-verify step to be worth doing.
	recastMargin = 70 * time.Second
	// channelListLimit is how many entries of a channel's streams tab to read:
	// upcoming streams are listed first, so a live one can sit far down the list.
	channelListLimit = 40
	// castWatchInterval and castWatchLimit bound the end-of-broadcast watcher.
	castWatchInterval = 90 * time.Second
	castWatchLimit    = 5 * time.Hour
)

// pickCastVideo chooses what to cast for a search result list: a live stream
// first, then an upcoming one starting soon, else the top result.
func pickCastVideo(results []ytdlp.VideoEntry, now time.Time) ytdlp.VideoEntry {
	if v, ok := pickLiveOrSoon(results, now); ok {
		return v
	}
	return results[0]
}

// pickLiveOrSoon returns a live entry, else an upcoming one starting soon.
func pickLiveOrSoon(results []ytdlp.VideoEntry, now time.Time) (ytdlp.VideoEntry, bool) {
	for _, v := range results {
		if v.LiveStatus == "is_live" {
			return v, true
		}
	}
	for _, v := range results {
		if v.LiveStatus != "is_upcoming" || v.ReleaseTimestamp == 0 {
			continue
		}
		if until := time.Unix(v.ReleaseTimestamp, 0).Sub(now); until <= upcomingWindow {
			return v, true
		}
	}
	return ytdlp.VideoEntry{}, false
}

// filterTitle keeps entries whose title contains substr, case-insensitively.
func filterTitle(results []ytdlp.VideoEntry, substr string) []ytdlp.VideoEntry {
	if substr == "" {
		return results
	}
	var out []ytdlp.VideoEntry
	for _, v := range results {
		if strings.Contains(strings.ToLower(v.Title), strings.ToLower(substr)) {
			out = append(out, v)
		}
	}
	return out
}

// videoID extracts the video id from a YouTube URL (watch?v=, youtu.be/,
// /live/, /shorts/, /embed/); anything else is taken to be an id already.
func videoID(ref string) string {
	ref = strings.TrimSpace(ref)
	u, err := url.Parse(ref)
	if err != nil || u.Host == "" {
		return ref
	}
	if id := u.Query().Get("v"); id != "" {
		return id
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if u.Host == "youtu.be" || strings.HasSuffix(u.Host, ".youtu.be") {
		return parts[0]
	}
	if len(parts) >= 2 && (parts[0] == "live" || parts[0] == "shorts" || parts[0] == "embed") {
		return parts[1]
	}
	return ref
}

// castTarget resolves what a chromecast job should cast: the configured video,
// else the channel's live stream, else the best keyword-search result.
func (a *App) castTarget(ctx context.Context, job config.JobConfig, jobName string) (ytdlp.VideoEntry, error) {
	if job.Video != "" {
		id := videoID(job.Video)
		return ytdlp.VideoEntry{ID: id, Title: "configured video " + id}, nil
	}
	limit := job.SearchLimit
	if limit <= 0 {
		limit = a.cfg.Global.SearchLimit
	}

	if job.Channel != "" {
		a.logger.Printf("[job:%s] looking for a live stream on channel %q", jobName, job.Channel)
		streams, err := a.ytdlp.ChannelStreams(ctx, job.Channel, channelListLimit)
		if err != nil {
			a.logger.Printf("[job:%s] channel listing failed: %v", jobName, err)
		} else if v, ok := pickLiveOrSoon(filterTitle(streams, job.Title), time.Now()); ok {
			return v, nil
		} else {
			a.logger.Printf("[job:%s] nothing live on channel %q", jobName, job.Channel)
		}
		if len(job.Keywords) == 0 {
			return ytdlp.VideoEntry{}, fmt.Errorf("no live stream on channel %q", job.Channel)
		}
	}

	queryString := query.Build(job.Keywords, job.DateFormat, job.DateLocale)
	a.logger.Printf("[job:%s] searching YouTube for %q (limit %d)", jobName, queryString, limit)
	results, err := a.ytdlp.Search(ctx, queryString, limit)
	if err != nil {
		return ytdlp.VideoEntry{}, fmt.Errorf("search: %w", err)
	}
	results = filterTitle(results, job.Title)
	if len(results) == 0 {
		return ytdlp.VideoEntry{}, fmt.Errorf("no results for query %q", queryString)
	}
	return pickCastVideo(results, time.Now()), nil
}

// stopWhenEnded watches a cast live stream in the background and quits the
// Chromecast's YouTube app once the broadcast has ended, so the device (and the
// projector, via CEC) is not left on an idle YouTube screen. Recordings are not
// watched. The watcher is independent of the job context and is lost if the
// process restarts.
func (a *App) stopWhenEnded(jobName, host, name string, v ytdlp.VideoEntry) {
	go func() {
		check := func() (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			return a.ytdlp.LiveStatus(ctx, v.ID)
		}
		// A configured video has no status yet; an unstarted stream errors, which
		// is treated as still to come.
		if status, err := check(); err == nil && !isLiveStatus(status) {
			a.logger.Printf("[job:%s] %s is %q, not a live stream; not watching for its end", jobName, v.ID, status)
			return
		}
		a.logger.Printf("[job:%s] watching %s; the cast on Chromecast %q stops when the broadcast ends", jobName, v.ID, name)
		for deadline := time.Now().Add(castWatchLimit); time.Now().Before(deadline); {
			time.Sleep(castWatchInterval)
			status, err := check()
			if err != nil || isLiveStatus(status) {
				continue
			}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			res, err := cast.Stop(ctx, host)
			cancel()
			if err != nil {
				a.logger.Printf("[job:%s] broadcast ended (%s); stopping Chromecast %q failed: %v", jobName, status, name, err)
				continue
			}
			a.logger.Printf("[job:%s] broadcast ended (%s); stopped the cast on Chromecast %q: %s", jobName, status, name, res)
			return
		}
		a.logger.Printf("[job:%s] gave up watching %s after %s", jobName, v.ID, castWatchLimit)
	}()
}

func isLiveStatus(s string) bool { return s == "is_live" || s == "is_upcoming" }

// runCast plays the job's video on the configured Chromecast instead of MPD.
// The device streams straight from YouTube, so nothing is downloaded.
func (a *App) runCast(ctx context.Context, job config.JobConfig, jobName string) error {
	host := a.cfg.Global.Chromecast.Host
	name := a.cfg.Global.Chromecast.Name
	if name == "" {
		name = host
	}

	v, err := a.castTarget(ctx, job, jobName)
	if err != nil {
		return err
	}
	a.logger.Printf("[job:%s] casting %q (%s, status %q) to Chromecast %q", jobName, v.Title, v.VideoURL(), v.LiveStatus, name)

	state, err := cast.Play(ctx, host, v.ID)
	if err != nil {
		return fmt.Errorf("cast: %w", err)
	}
	a.logger.Printf("[job:%s] cast started on Chromecast %q, state=%s (continues independently)", jobName, name, state)
	a.stopWhenEnded(jobName, host, name, v)

	// An upcoming stream shows a waiting room; make sure it actually started
	// once the broadcast is due, and cast again if the device did not follow.
	if v.LiveStatus != "is_upcoming" || v.ReleaseTimestamp == 0 {
		return nil
	}
	checkAt := time.Unix(v.ReleaseTimestamp, 0).Add(startGrace)
	deadline, hasDeadline := ctx.Deadline()
	if hasDeadline && checkAt.After(deadline.Add(-recastMargin)) {
		a.logger.Printf("[job:%s] stream due at %s does not fit the job deadline; not verifying start", jobName, checkAt.Format("15:04:05"))
		return nil
	}
	if wait := time.Until(checkAt); wait > 0 {
		a.logger.Printf("[job:%s] waiting %s for the broadcast to start", jobName, wait.Round(time.Second))
		select {
		case <-ctx.Done():
			return fmt.Errorf("cast: waiting for broadcast start: %w", ctx.Err())
		case <-time.After(wait):
		}
	}
	state, err = cast.Status(ctx, host)
	if err != nil {
		return fmt.Errorf("cast: status after start: %w", err)
	}
	if cast.Active(state) {
		a.logger.Printf("[job:%s] broadcast playing on Chromecast %q, state=%s", jobName, name, state)
		return nil
	}
	a.logger.Printf("[job:%s] Chromecast state=%s after the broadcast start; casting again", jobName, state)
	state, err = cast.Play(ctx, host, v.ID)
	if err != nil {
		return fmt.Errorf("cast again: %w", err)
	}
	a.logger.Printf("[job:%s] re-cast on Chromecast %q, state=%s", jobName, name, state)
	return nil
}
