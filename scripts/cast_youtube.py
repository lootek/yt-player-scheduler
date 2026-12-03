#!/usr/bin/env python3
"""Cast a YouTube video to a Chromecast through its YouTube app.

Prints "state=<player_state>" on stdout. Exit code != 0 on connection/cast errors.
"""
import argparse
import sys
import time

import pychromecast
from pychromecast.quick_play import quick_play


YOUTUBE_APP_ID = "233637DE"


def connect(host, timeout):
    cast = pychromecast.get_chromecast_from_host((host, 8009, None, None, None))
    cast.wait(timeout=timeout)
    return cast


def state(cast):
    return cast.media_controller.status.player_state or "UNKNOWN"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--host", required=True)
    ap.add_argument("--video-id")
    ap.add_argument("--status-only", action="store_true")
    ap.add_argument("--quit", action="store_true", help="quit the YouTube app if it is running")
    ap.add_argument("--connect-timeout", type=float, default=15)
    ap.add_argument("--settle", type=float, default=20, help="seconds to wait for PLAYING/BUFFERING after casting")
    args = ap.parse_args()

    if not args.status_only and not args.quit and not args.video_id:
        ap.error("--video-id is required unless --status-only or --quit")

    cast = connect(args.host, args.connect_timeout)
    try:
        if args.status_only:
            print("state=%s" % state(cast))
            return 0
        if args.quit:
            if cast.app_id == YOUTUBE_APP_ID:
                cast.quit_app()
                print("state=QUIT")
            else:
                print("state=NOT_RUNNING")
            return 0
        quick_play(cast, "youtube", {"media_id": args.video_id})
        deadline = time.time() + args.settle
        while time.time() < deadline:
            if state(cast) in ("PLAYING", "BUFFERING"):
                break
            time.sleep(1)
        print("state=%s" % state(cast))
        return 0
    finally:
        cast.disconnect()


if __name__ == "__main__":
    sys.exit(main())
