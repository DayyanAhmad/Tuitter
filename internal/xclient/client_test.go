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
	wantMedia := []string{"https://pbs.twimg.com/1.jpg", "https://pbs.twimg.com/2.jpg"}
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
