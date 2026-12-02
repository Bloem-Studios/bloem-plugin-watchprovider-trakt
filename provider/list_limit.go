package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// fullListRetry is how long a list Trakt reported full stays full in this
// process. Further adds to it within that time are refused without a request;
// the next scheduled sync, an hour later, asks Trakt again in case the owner
// made room.
const fullListRetry = 30 * time.Minute

// listFullKey names one account's list: a connection's access token and the
// list's add endpoint.
func listFullKey(token, path string) string {
	return path + "\x00" + token
}

func (s *Server) listFullUntil(token, path string) (time.Time, bool) {
	s.fullListsMu.Lock()
	defer s.fullListsMu.Unlock()
	until, ok := s.fullLists[listFullKey(token, path)]
	if ok && !s.clock().Before(until) {
		delete(s.fullLists, listFullKey(token, path))
		return time.Time{}, false
	}
	return until, ok
}

func (s *Server) markListFull(token, path string) {
	s.fullListsMu.Lock()
	defer s.fullListsMu.Unlock()
	if s.fullLists == nil {
		s.fullLists = map[string]time.Time{}
	}
	s.fullLists[listFullKey(token, path)] = s.clock().Add(fullListRetry)
}

// listName is the list an add endpoint writes, as people know it on Trakt.
func listName(path string) string {
	switch path {
	case "/sync/watchlist":
		return "watchlist"
	case "/sync/favorites":
		return "favorites"
	default:
		return "dropped shows"
	}
}

func listFullMessage(path string, limit int) string {
	if limit > 0 {
		return fmt.Sprintf("Not added: the Trakt %s is full (this Trakt account holds up to %d items; Trakt VIP raises the limit)", listName(path), limit)
	}
	return fmt.Sprintf("Not added: the Trakt %s is full (Trakt VIP raises the limit)", listName(path))
}

// listRoom asks Trakt how many items the list at path holds, by reading one
// row and its X-Pagination-Item-Count. ok is false when Trakt does not say.
func listRoom(ctx context.Context, client *apiClient, path string, limit int) (int, bool) {
	var rows []map[string]any
	_, header, fault := client.do(ctx, http.MethodGet, path, url.Values{"page": {"1"}, "limit": {"1"}}, nil, &rows)
	if fault != nil {
		return 0, false
	}
	raw := strings.TrimSpace(header.Get("X-Pagination-Item-Count"))
	count, ok := positiveHeaderInt(header, "X-Pagination-Item-Count")
	if !ok && raw != "0" {
		return 0, false
	}
	return limit - count, true
}

// fillList handles Trakt's 420 on an add to a list that a free account caps
// (the watchlist holds 500 items). It adds as many of items as still fit, in
// one request, and refuses the rest one by one, so a full list is reported on
// the titles it left out instead of failing the whole sync every hour.
func fillList(ctx context.Context, client *apiClient, write listWrite, group eventGroup, items []listItem, header http.Header) {
	limit, _ := positiveHeaderInt(header, "X-Account-Limit")
	client.server.markListFull(client.token, write.path)
	refuse := func(rest []listItem) {
		for _, item := range rest {
			group.reject(item.index, listFullMessage(write.path, limit))
		}
	}
	if limit == 0 {
		refuse(items)
		return
	}
	room, ok := listRoom(ctx, client, write.path, limit)
	if !ok || room <= 0 || room >= len(items) {
		refuse(items)
		return
	}
	var payload traktIDList
	for _, item := range items[:room] {
		payload.add(item)
	}
	var response traktNotFoundResponse
	if _, _, fault := client.do(ctx, http.MethodPost, write.path, nil, payload, &response); fault != nil {
		refuse(items)
		return
	}
	group.settle(items[:room], response.NotFound, false)
	refuse(items[room:])
}
