package provider

import (
	"context"
	"math"
	"net/http"
	"time"

	pluginv1 "github.com/Bloem-Studios/bloem-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

// applyScrobble forwards one playback event. Trakt itself decides from the
// progress whether a stop records a play (at 80% or more), as it did for
// Silo's built-in provider.
func (s *Server) applyScrobble(ctx context.Context, client *apiClient, operation pluginv1.WatchSyncOperation, group eventGroup) *pluginv1.WatchSyncFault {
	index := group.pending[0]
	event := group.events[index]
	if kind := mediaKind(event.GetMedia()); kind != kindMovie && kind != kindEpisode {
		group.reject(index, "Trakt scrobbles movies and episodes only")
		return nil
	}
	path := "/scrobble/start"
	switch operation {
	case pluginv1.WatchSyncOperation_WATCH_SYNC_OPERATION_SCROBBLE_PAUSE:
		path = "/scrobble/pause"
	case pluginv1.WatchSyncOperation_WATCH_SYNC_OPERATION_SCROBBLE_STOP:
		path = "/scrobble/stop"
	}
	if !validScrobbleMedia(event.GetMedia()) {
		group.reject(index, "Scrobble event needs an IMDb, TMDB, TVDB, or Trakt ID")
		return nil
	}
	status, _, fault := client.do(ctx, http.MethodPost, path, nil, scrobblePayload(event, s.clock()), nil)
	if fault != nil {
		// Trakt answers 409 when it scrobbled the same item moments ago, so a
		// redelivered stop does not record a second play.
		if status == http.StatusConflict {
			group.set(index, pluginv1.WatchSyncApplyStatus_WATCH_SYNC_APPLY_STATUS_NO_CHANGE)
			return nil
		}
		return group.fail([]int{index}, fault)
	}
	group.set(index, pluginv1.WatchSyncApplyStatus_WATCH_SYNC_APPLY_STATUS_APPLIED)
	return nil
}

func validScrobbleMedia(media *pluginv1.WatchSyncMedia) bool {
	ids := traktIDsFrom(media.GetExternalIds())
	if mediaKind(media) != kindEpisode {
		return sendableIDs(ids)
	}
	if sendableIDs(ids) {
		return true
	}
	showIDs := traktIDsFrom(media.GetSeriesExternalIds())
	return sendableIDs(showIDs) && media.GetSeasonNumber() >= 0 && media.GetEpisodeNumber() >= 0
}

// scrobblePayload names an episode by its own ids, or by its show's ids and
// its season and episode numbers when it has none.
func scrobblePayload(event *pluginv1.WatchSyncEvent, now time.Time) map[string]any {
	progress := 0.0
	dur := event.GetDurationSeconds()
	pos := event.GetPositionSeconds()
	if dur > 0 && !math.IsNaN(dur) && !math.IsInf(dur, 0) && !math.IsNaN(pos) && !math.IsInf(pos, 0) {
		progress = pos / dur * 100
		if progress < 0 {
			progress = 0
		} else if progress > 100 {
			progress = 100
		}
	}
	payload := map[string]any{
		"progress":    progress,
		"app_version": "Bloem",
		"app_date":    now.UTC().Format("2006-01-02"),
	}
	media := event.GetMedia()
	ids := traktIDsFrom(media.GetExternalIds())
	switch {
	case mediaKind(media) != kindEpisode:
		payload["movie"] = map[string]any{"ids": ids}
	case sendableIDs(ids):
		payload["episode"] = map[string]any{"ids": ids}
	default:
		payload["show"] = map[string]any{"ids": traktIDsFrom(media.GetSeriesExternalIds())}
		payload["episode"] = map[string]any{"season": media.GetSeasonNumber(), "number": media.GetEpisodeNumber()}
	}
	return payload
}
