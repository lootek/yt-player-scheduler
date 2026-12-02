package app

import (
	"context"
	"fmt"
	"time"

	"github.com/lootek/yt-rpi-player/internal/cast"
	"github.com/lootek/yt-rpi-player/internal/config"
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
)

// pickCastVideo chooses what to cast for a search result list: a live stream
// first, then an upcoming one starting soon, else the top result.
func pickCastVideo(results []ytdlp.VideoEntry, now time.Time) ytdlp.VideoEntry {
	for _, v := range results {
		if v.LiveStatus == "is_live" {
			return v
		}
	}
	for _, v := range results {
		if v.LiveStatus != "is_upcoming" || v.ReleaseTimestamp == 0 {
			continue
		}
		if until := time.Unix(v.ReleaseTimestamp, 0).Sub(now); until <= upcomingWindow {
			return v
		}
	}
	return results[0]
}

// runCast plays the job's video on the configured Chromecast instead of MPD.
// The device streams straight from YouTube, so nothing is downloaded.
func (a *App) runCast(ctx context.Context, job config.JobConfig, jobName string, results []ytdlp.VideoEntry) error {
	host := a.cfg.Global.Chromecast.Host
	name := a.cfg.Global.Chromecast.Name
	if name == "" {
		name = host
	}

	v := pickCastVideo(results, time.Now())
	a.logger.Printf("[job:%s] casting %q (%s, status %q) to Chromecast %q", jobName, v.Title, v.VideoURL(), v.LiveStatus, name)

	state, err := cast.Play(ctx, host, v.ID)
	if err != nil {
		return fmt.Errorf("cast: %w", err)
	}
	a.logger.Printf("[job:%s] cast started on Chromecast %q, state=%s (continues independently)", jobName, name, state)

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
