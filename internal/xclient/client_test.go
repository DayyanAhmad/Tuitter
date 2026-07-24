package xclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLoadHomeTimelineMapsFixtureAndAuthenticatesRequest(t *testing.T) {
	fixture, err := os.ReadFile("testdata/home_timeline.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/i/api/graphql/") || !strings.HasSuffix(r.URL.Path, "/HomeTimeline") {
			t.Fatalf("path = %q, want HomeTimeline GraphQL path", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer ") {
			t.Errorf("Authorization = %q, want Bearer token", got)
		}
		if got := r.Header.Get("X-Csrf-Token"); got != "csrf-value" {
			t.Errorf("X-Csrf-Token = %q, want %q", got, "csrf-value")
		}
		if got := r.Header.Get("Cookie"); got != "auth_token=session-token; ct0=csrf-value" {
			t.Errorf("Cookie = %q", got)
		}
		if got := r.URL.Query().Get("variables"); !strings.Contains(got, `"count":20`) {
			t.Errorf("variables = %q, want count", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	posts, err := New(server.Client(), server.URL).LoadHomeTimeline(
		context.Background(),
		Session{AuthToken: "session-token", CT0: "csrf-value"},
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 2 {
		t.Fatalf("got %d posts, want 2", len(posts))
	}

	first := posts[0]
	if first.ID != "1" || first.DisplayName != "Alice" || first.Handle != "@alice" {
		t.Errorf("first identity = %+v", first)
	}
	if first.Text != "The full note text" {
		t.Errorf("first text = %q", first.Text)
	}
	if first.LikeCount != 10 || first.ReplyCount != 1 || !first.Liked {
		t.Errorf("first engagement = %+v", first)
	}
	if first.URL != "https://x.com/alice/status/1" {
		t.Errorf("first URL = %q", first.URL)
	}
	wantMedia := []string{
		"https://pbs.twimg.com/1.jpg",
		"https://pbs.twimg.com/skip-video.jpg",
		"https://pbs.twimg.com/2.jpg",
	}
	if len(first.MediaURLs) != len(wantMedia) {
		t.Fatalf("first MediaURLs = %#v, want %#v", first.MediaURLs, wantMedia)
	}
	for i, url := range wantMedia {
		if first.MediaURLs[i] != url {
			t.Errorf("MediaURLs[%d] = %q, want %q", i, first.MediaURLs[i], url)
		}
	}
	if first.RelativeTime == "" {
		t.Error("first RelativeTime is empty")
	}

	second := posts[1]
	if second.ID != "20" || second.DisplayName != "Carol" || second.Handle != "@carol" {
		t.Errorf("second identity = %+v", second)
	}
	if second.Text != "Original reposted post" || second.LikeCount != 50 || second.ReplyCount != 2 {
		t.Errorf("second content = %+v", second)
	}
	if second.URL != "https://x.com/carol/status/20" {
		t.Errorf("second URL = %q", second.URL)
	}
}

func TestLoadHomeTimelineMapsURLEntitiesOntoPostLinks(t *testing.T) {
	fixture, err := os.ReadFile("testdata/home_timeline_with_urls.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	posts, err := New(server.Client(), server.URL).LoadHomeTimeline(
		context.Background(),
		Session{AuthToken: "session-token", CT0: "csrf-value"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Fatalf("got %d posts, want 2", len(posts))
	}

	linked := posts[0]
	if linked.ID != "50" {
		t.Fatalf("first ID = %q, want 50", linked.ID)
	}
	if len(linked.Links) != 2 {
		t.Fatalf("Links = %#v, want 2 entities", linked.Links)
	}

	body := linked.Links[0]
	if body.URL != "https://t.co/abc123" {
		t.Errorf("body link URL = %q", body.URL)
	}
	if body.Display != "kero.sh/docs" {
		t.Errorf("body link Display = %q, want kero.sh/docs", body.Display)
	}
	if body.Target != "https://kero.sh/docs" {
		t.Errorf("body link Target = %q, want expanded URL", body.Target)
	}
	if body.Start != 6 || body.End != 25 {
		t.Errorf("body link indices = [%d,%d], want [6,25]", body.Start, body.End)
	}
	if body.MediaTail {
		t.Error("body link should not be MediaTail")
	}

	tail := linked.Links[1]
	if tail.URL != "https://t.co/media99" {
		t.Errorf("media link URL = %q", tail.URL)
	}
	if !tail.MediaTail {
		t.Error("media-card URL entity should be MediaTail")
	}
	if len(linked.MediaURLs) != 1 || linked.MediaURLs[0] != "https://pbs.twimg.com/media/photo.jpg" {
		t.Errorf("MediaURLs = %#v", linked.MediaURLs)
	}

	plain := posts[1]
	if len(plain.Links) != 0 {
		t.Errorf("plain post Links = %#v, want empty", plain.Links)
	}
}

func TestLoadHomeTimelineMapsNoteTweetEntitySetOntoPostLinks(t *testing.T) {
	fixture, err := os.ReadFile("testdata/home_timeline_note_tweet_urls.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	posts, err := New(server.Client(), server.URL).LoadHomeTimeline(
		context.Background(),
		Session{AuthToken: "session-token", CT0: "csrf-value"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}
	post := posts[0]
	if !strings.Contains(post.Text, "Multi-select fields for Projects") {
		t.Fatalf("expected note_tweet body, got %q", post.Text)
	}
	if len(post.Links) != 1 {
		t.Fatalf("Links = %#v, want 1 from note entity_set", post.Links)
	}
	link := post.Links[0]
	if link.Display != "github.blog/changelog/2026…" {
		t.Errorf("Display = %q", link.Display)
	}
	if link.Target != "https://github.blog/changelog/2026-07-22-multi-select/" {
		t.Errorf("Target = %q", link.Target)
	}
	if link.Start != 196 || link.End != 219 {
		t.Errorf("indices = [%d,%d], want [196,219]", link.Start, link.End)
	}
}

func TestLoadHomeTimelineUnwrapsVisibilityAndSynthesizesMediaTail(t *testing.T) {
	fixture, err := os.ReadFile("testdata/home_timeline_visibility_urls.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	posts, err := New(server.Client(), server.URL).LoadHomeTimeline(
		context.Background(),
		Session{AuthToken: "session-token", CT0: "csrf-value"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 2 {
		t.Fatalf("got %d posts, want 2", len(posts))
	}

	wrapped := posts[0]
	if wrapped.ID != "70" {
		t.Fatalf("visibility-wrapped ID = %q, want 70", wrapped.ID)
	}
	if len(wrapped.Links) != 1 {
		t.Fatalf("wrapped Links = %#v, want 1", wrapped.Links)
	}
	if wrapped.Links[0].Display != "img2three.js.org" {
		t.Errorf("wrapped Display = %q", wrapped.Links[0].Display)
	}
	if wrapped.Links[0].Start != 13 || wrapped.Links[0].End != 36 {
		t.Errorf("wrapped indices = [%d,%d]", wrapped.Links[0].Start, wrapped.Links[0].End)
	}

	mediaOnly := posts[1]
	if mediaOnly.ID != "71" {
		t.Fatalf("media-only ID = %q, want 71", mediaOnly.ID)
	}
	if len(mediaOnly.Links) != 1 {
		t.Fatalf("media-only Links = %#v, want synthesized MediaTail", mediaOnly.Links)
	}
	if !mediaOnly.Links[0].MediaTail {
		t.Error("media-only link should be MediaTail")
	}
	if mediaOnly.Links[0].URL != "https://t.co/VMKAMdl8g3" {
		t.Errorf("media-only URL = %q", mediaOnly.Links[0].URL)
	}
	if mediaOnly.Links[0].Start != 8 || mediaOnly.Links[0].End != 31 {
		t.Errorf("media-only indices = [%d,%d]", mediaOnly.Links[0].Start, mediaOnly.Links[0].End)
	}
}

func TestLoadHomeTimelineUsesGifPosterAsMediaAndMarksMediaTail(t *testing.T) {
	fixture, err := os.ReadFile("testdata/home_timeline_gif_poster.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	posts, err := New(server.Client(), server.URL).LoadHomeTimeline(
		context.Background(),
		Session{AuthToken: "session-token", CT0: "csrf-value"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 1 {
		t.Fatalf("got %d posts, want 1", len(posts))
	}
	post := posts[0]
	if len(post.MediaURLs) != 1 || post.MediaURLs[0] != "https://pbs.twimg.com/tweet_video_thumb/rain.jpg" {
		t.Fatalf("MediaURLs = %#v, want GIF poster", post.MediaURLs)
	}
	if len(post.Links) != 2 {
		t.Fatalf("Links = %#v, want body + media tail", post.Links)
	}
	if post.Links[0].Display != "canvasui.dev/docs/component…" || post.Links[0].MediaTail {
		t.Errorf("body link = %#v", post.Links[0])
	}
	if !post.Links[1].MediaTail || post.Links[1].Display != "pic.x.com/UFe8rIOPGE" {
		t.Errorf("media link = %#v", post.Links[1])
	}
}

func TestLoadHomeTimelineMapsAuthFailureToSessionExpired(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			defer server.Close()

			_, err := New(server.Client(), server.URL).LoadHomeTimeline(context.Background(), Session{})
			if !errors.Is(err, ErrSessionExpired) {
				t.Fatalf("error = %v, want ErrSessionExpired", err)
			}
		})
	}
}

func TestToggleLikeMutatesPostAndAuthenticatesRequest(t *testing.T) {
	tests := []struct {
		name          string
		liked         bool
		operationName string
	}{
		{name: "like", liked: false, operationName: "FavoriteTweet"},
		{name: "unlike", liked: true, operationName: "UnfavoriteTweet"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					t.Errorf("method = %s, want POST", r.Method)
				}
				if !strings.HasPrefix(r.URL.Path, "/i/api/graphql/") || !strings.HasSuffix(r.URL.Path, "/"+test.operationName) {
					t.Errorf("path = %q, want %s GraphQL path", r.URL.Path, test.operationName)
				}
				if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer ") {
					t.Errorf("Authorization = %q, want Bearer token", got)
				}
				if got := r.Header.Get("X-Csrf-Token"); got != "csrf-value" {
					t.Errorf("X-Csrf-Token = %q, want %q", got, "csrf-value")
				}
				if got := r.Header.Get("Cookie"); got != "auth_token=session-token; ct0=csrf-value" {
					t.Errorf("Cookie = %q", got)
				}

				var payload struct {
					Variables struct {
						TweetID string `json:"tweet_id"`
					} `json:"variables"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if payload.Variables.TweetID != "post-id" {
					t.Errorf("tweet_id = %q, want %q", payload.Variables.TweetID, "post-id")
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			err := New(server.Client(), server.URL).ToggleLike(
				context.Background(),
				Session{AuthToken: "session-token", CT0: "csrf-value"},
				"post-id",
				test.liked,
			)
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestToggleLikeMapsAuthFailureToSessionExpired(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			defer server.Close()

			err := New(server.Client(), server.URL).ToggleLike(context.Background(), Session{}, "post-id", false)
			if !errors.Is(err, ErrSessionExpired) {
				t.Fatalf("error = %v, want ErrSessionExpired", err)
			}
		})
	}
}

func TestLoadTweetRepliesMapsFixtureAndAuthenticatesRequest(t *testing.T) {
	fixture, err := os.ReadFile("testdata/tweet_detail.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/i/api/graphql/") || !strings.HasSuffix(r.URL.Path, "/TweetDetail") {
			t.Fatalf("path = %q, want TweetDetail GraphQL path", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer ") {
			t.Errorf("Authorization = %q, want Bearer token", got)
		}
		if got := r.Header.Get("X-Csrf-Token"); got != "csrf-value" {
			t.Errorf("X-Csrf-Token = %q, want %q", got, "csrf-value")
		}
		if got := r.Header.Get("Cookie"); got != "auth_token=session-token; ct0=csrf-value" {
			t.Errorf("Cookie = %q", got)
		}
		variables := r.URL.Query().Get("variables")
		if !strings.Contains(variables, `"focalTweetId":"100"`) {
			t.Errorf("variables = %q, want focalTweetId 100", variables)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	page, err := New(server.Client(), server.URL).LoadTweetReplies(
		context.Background(),
		Session{AuthToken: "session-token", CT0: "csrf-value"},
		"100",
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	if page.NextCursor != "conversation-cursor" {
		t.Errorf("NextCursor = %q, want conversation-cursor", page.NextCursor)
	}
	if len(page.Posts) != 2 {
		t.Fatalf("got %d replies, want 2 (focal tweet excluded)", len(page.Posts))
	}

	first := page.Posts[0]
	if first.ID != "101" || first.DisplayName != "Author B" || first.Handle != "@authorb" {
		t.Errorf("first identity = %+v", first)
	}
	if first.Text != "reply tweet" || first.LikeCount != 5 || first.ReplyCount != 0 || !first.Liked {
		t.Errorf("first content = %+v", first)
	}
	if first.URL != "https://x.com/authorb/status/101" {
		t.Errorf("first URL = %q", first.URL)
	}
	if first.RelativeTime == "" {
		t.Error("first RelativeTime is empty")
	}

	second := page.Posts[1]
	if second.ID != "102" || second.DisplayName != "Author C" || second.Handle != "@authorc" {
		t.Errorf("second identity = %+v", second)
	}
	if second.Text != "second reply" || second.LikeCount != 2 || second.ReplyCount != 1 {
		t.Errorf("second content = %+v", second)
	}
	if len(second.MediaURLs) != 1 || second.MediaURLs[0] != "https://pbs.twimg.com/reply-photo.jpg" {
		t.Errorf("second MediaURLs = %#v", second.MediaURLs)
	}
}

func TestLoadTweetRepliesExcludesConversationAncestors(t *testing.T) {
	fixture, err := os.ReadFile("testdata/tweet_detail_with_ancestor.json")
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	page, err := New(server.Client(), server.URL).LoadTweetReplies(
		context.Background(),
		Session{AuthToken: "session-token", CT0: "csrf-value"},
		"100",
		"",
	)
	if err != nil {
		t.Fatal(err)
	}

	if len(page.Posts) != 1 {
		t.Fatalf("got %d replies, want 1 (ancestor excluded)", len(page.Posts))
	}
	if page.Posts[0].ID != "101" {
		t.Errorf("reply ID = %q, want 101 (not ancestor 99)", page.Posts[0].ID)
	}
}

func TestLoadTweetRepliesMapsAuthFailureToSessionExpired(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
			}))
			defer server.Close()

			_, err := New(server.Client(), server.URL).LoadTweetReplies(context.Background(), Session{}, "100", "")
			if !errors.Is(err, ErrSessionExpired) {
				t.Fatalf("error = %v, want ErrSessionExpired", err)
			}
		})
	}
}
