package xclient

import (
	"context"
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
	if first.ID != "1" || first.DisplayName != "Alice" || first.Handle != "alice" {
		t.Errorf("first identity = %+v", first)
	}
	if first.Text != "The full note text" {
		t.Errorf("first text = %q", first.Text)
	}
	if first.LikeCount != 10 || first.ReplyCount != 1 || !first.Liked {
		t.Errorf("first engagement = %+v", first)
	}
	if first.MediaURL != "https://pbs.twimg.com/1.jpg" || first.URL != "https://x.com/alice/status/1" {
		t.Errorf("first media/url = %+v", first)
	}
	if first.RelativeTime == "" {
		t.Error("first RelativeTime is empty")
	}

	second := posts[1]
	if second.ID != "20" || second.DisplayName != "Carol" || second.Handle != "carol" {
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
