// Package xclient loads Timeline data from X's web GraphQL API.
package xclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/local/xeeting/internal/domain"
)

const (
	defaultBaseURL       = "https://x.com"
	homeTimelineQuery    = "c-CzHF1LboFilMpsx4ZCrQ"
	favoriteTweetQuery   = "lI07N6Otwv1PhnEgXILM7A"
	unfavoriteTweetQuery = "ZYKSe-w7KEslx3JhSIk5LA"
	webBearerToken       = "AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3D1Zv7ttfk8LF81IUq16cHjhLTvJu4FA33AGWWjCpTnA"
)

// ErrSessionExpired indicates that X rejected the supplied Session.
var ErrSessionExpired = errors.New("session expired")

// Session is the browser-cookie pair X requires for authenticated web requests.
type Session struct {
	AuthToken string
	CT0       string
}

// Client loads data from X's web GraphQL API.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// New constructs a Client. baseURL is injectable to support fixture-backed HTTP tests.
func New(httpClient *http.Client, baseURL string) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{
		httpClient: httpClient,
		baseURL:    strings.TrimRight(baseURL, "/"),
	}
}

// LoadHomeTimeline loads the first page of the authenticated user's home Timeline.
func (c *Client) LoadHomeTimeline(ctx context.Context, session Session) ([]domain.Post, error) {
	endpoint, err := c.homeTimelineURL()
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create home Timeline request: %w", err)
	}
	request.Header.Set("Authorization", "Bearer "+webBearerToken)
	request.Header.Set("Cookie", "auth_token="+session.AuthToken+"; ct0="+session.CT0)
	request.Header.Set("X-Csrf-Token", session.CT0)
	request.Header.Set("X-Twitter-Active-User", "yes")
	request.Header.Set("X-Twitter-Auth-Type", "OAuth2Session")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("load home Timeline: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return nil, ErrSessionExpired
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("load home Timeline: unexpected HTTP status %s", response.Status)
	}

	var payload homeTimelineResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode home Timeline response: %w", err)
	}

	return payload.posts(), nil
}

// ToggleLike likes a Post when liked is false and unlikes it when liked is true.
func (c *Client) ToggleLike(ctx context.Context, session Session, postID string, liked bool) error {
	queryID := favoriteTweetQuery
	operationName := "FavoriteTweet"
	variables := map[string]any{"tweet_id": postID}
	if liked {
		queryID = unfavoriteTweetQuery
		operationName = "UnfavoriteTweet"
		variables["dark_request"] = false
	}

	body, err := json.Marshal(map[string]any{
		"variables": variables,
		"queryId":   queryID,
	})
	if err != nil {
		return fmt.Errorf("encode %s request: %w", operationName, err)
	}

	endpoint := c.baseURL + "/i/api/graphql/" + queryID + "/" + operationName
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("create %s request: %w", operationName, err)
	}
	request.Header.Set("Authorization", "Bearer "+webBearerToken)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Cookie", "auth_token="+session.AuthToken+"; ct0="+session.CT0)
	request.Header.Set("X-Csrf-Token", session.CT0)
	request.Header.Set("X-Twitter-Active-User", "yes")
	request.Header.Set("X-Twitter-Auth-Type", "OAuth2Session")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("%s: %w", operationName, err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return ErrSessionExpired
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%s: unexpected HTTP status %s", operationName, response.Status)
	}
	return nil
}

func (c *Client) homeTimelineURL() (string, error) {
	variables, err := json.Marshal(map[string]any{
		"count":                  20,
		"includePromotedContent": false,
		"latestControlAvailable": true,
		"requestContext":         "launch",
	})
	if err != nil {
		return "", fmt.Errorf("encode home Timeline variables: %w", err)
	}
	features, err := json.Marshal(map[string]bool{
		"responsive_web_graphql_timeline_navigation_enabled": true,
		"longform_notetweets_consumption_enabled":            true,
		"view_counts_everywhere_api_enabled":                 true,
	})
	if err != nil {
		return "", fmt.Errorf("encode home Timeline features: %w", err)
	}

	endpoint := c.baseURL + "/i/api/graphql/" + homeTimelineQuery + "/HomeTimeline"
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parse home Timeline endpoint: %w", err)
	}
	query := parsed.Query()
	query.Set("variables", string(variables))
	query.Set("features", string(features))
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

type homeTimelineResponse struct {
	Data struct {
		Home struct {
			Timeline struct {
				Instructions []timelineInstruction `json:"instructions"`
			} `json:"home_timeline_urt"`
		} `json:"home"`
	} `json:"data"`
}

type timelineInstruction struct {
	Entries []timelineEntry `json:"entries"`
}

type timelineEntry struct {
	Content struct {
		ItemContent struct {
			TweetResults struct {
				Result *graphQLTweet `json:"result"`
			} `json:"tweet_results"`
		} `json:"itemContent"`
	} `json:"content"`
}

type graphQLTweet struct {
	ID   string `json:"rest_id"`
	Core struct {
		UserResults struct {
			Result struct {
				Legacy graphQLUser `json:"legacy"`
			} `json:"result"`
		} `json:"user_results"`
	} `json:"core"`
	Legacy struct {
		FullText      string `json:"full_text"`
		CreatedAt     string `json:"created_at"`
		FavoriteCount int    `json:"favorite_count"`
		ReplyCount    int    `json:"reply_count"`
		Favorited     bool   `json:"favorited"`
		Extended      struct {
			Media []graphQLMedia `json:"media"`
		} `json:"extended_entities"`
		RetweetedStatus struct {
			Result *graphQLTweet `json:"result"`
		} `json:"retweeted_status_result"`
	} `json:"legacy"`
	NoteTweet struct {
		Results struct {
			Result struct {
				Text string `json:"text"`
			} `json:"result"`
		} `json:"note_tweet_results"`
	} `json:"note_tweet"`
}

type graphQLUser struct {
	Name       string `json:"name"`
	ScreenName string `json:"screen_name"`
}

type graphQLMedia struct {
	Type  string `json:"type"`
	Image string `json:"media_url_https"`
}

func (payload homeTimelineResponse) posts() []domain.Post {
	var posts []domain.Post
	for _, instruction := range payload.Data.Home.Timeline.Instructions {
		for _, entry := range instruction.Entries {
			if tweet := entry.Content.ItemContent.TweetResults.Result; tweet != nil {
				posts = append(posts, tweet.post())
			}
		}
	}
	return posts
}

func (tweet *graphQLTweet) post() domain.Post {
	for tweet.Legacy.RetweetedStatus.Result != nil {
		tweet = tweet.Legacy.RetweetedStatus.Result
	}

	text := tweet.Legacy.FullText
	if noteText := tweet.NoteTweet.Results.Result.Text; noteText != "" {
		text = noteText
	}
	handle := tweet.Core.UserResults.Result.Legacy.ScreenName
	post := domain.Post{
		ID:           tweet.ID,
		DisplayName:  tweet.Core.UserResults.Result.Legacy.Name,
		Handle:       handle,
		RelativeTime: relativeTime(tweet.Legacy.CreatedAt, time.Now()),
		Text:         text,
		LikeCount:    tweet.Legacy.FavoriteCount,
		ReplyCount:   tweet.Legacy.ReplyCount,
		Liked:        tweet.Legacy.Favorited,
		URL:          "https://x.com/" + handle + "/status/" + tweet.ID,
	}
	for _, media := range tweet.Legacy.Extended.Media {
		if media.Type == "photo" {
			post.MediaURL = media.Image
			break
		}
	}
	return post
}

func relativeTime(createdAt string, now time.Time) string {
	created, err := time.Parse(time.RubyDate, createdAt)
	if err != nil {
		return ""
	}
	age := now.Sub(created)
	if age < time.Minute {
		return "now"
	}
	if age < time.Hour {
		return fmt.Sprintf("%dm", int(age/time.Minute))
	}
	if age < 24*time.Hour {
		return fmt.Sprintf("%dh", int(age/time.Hour))
	}
	if age < 7*24*time.Hour {
		return fmt.Sprintf("%dd", int(age/(24*time.Hour)))
	}
	if age < 30*24*time.Hour {
		return fmt.Sprintf("%dw", int(age/(7*24*time.Hour)))
	}
	if age < 365*24*time.Hour {
		return fmt.Sprintf("%dmo", int(age/(30*24*time.Hour)))
	}
	return fmt.Sprintf("%dy", int(age/(365*24*time.Hour)))
}
