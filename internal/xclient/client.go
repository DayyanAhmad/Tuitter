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
	tweetDetailQuery     = "xd_EMdYvB9hfZsZ6Idri0w"
	favoriteTweetQuery   = "lI07N6Otwv1PhnEgXILM7A"
	unfavoriteTweetQuery = "ZYKSe-w7KEslx3JhSIk5LA"
	webBearerToken       = "AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3D1Zv7ttfk8LF81IUq16cHjhLTvJu4FA33AGWWjCpTnA"
)

// ConversationPage is one page of replies under a Post (API default order).
type ConversationPage struct {
	Posts      []domain.Post
	NextCursor string
}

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
	setSessionHeaders(request, session)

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

// LoadTweetReplies loads one page of replies for the given Post via TweetDetail.
// Pass an empty cursor for the first page; a non-empty cursor requests the next page.
func (c *Client) LoadTweetReplies(ctx context.Context, session Session, tweetID, cursor string) (ConversationPage, error) {
	endpoint, err := c.tweetDetailURL(tweetID, cursor)
	if err != nil {
		return ConversationPage{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ConversationPage{}, fmt.Errorf("create TweetDetail request: %w", err)
	}
	setSessionHeaders(request, session)

	response, err := c.httpClient.Do(request)
	if err != nil {
		return ConversationPage{}, fmt.Errorf("load TweetDetail: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return ConversationPage{}, ErrSessionExpired
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return ConversationPage{}, fmt.Errorf("load TweetDetail: unexpected HTTP status %s", response.Status)
	}

	var payload tweetDetailResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return ConversationPage{}, fmt.Errorf("decode TweetDetail response: %w", err)
	}

	return payload.page(tweetID), nil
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
	request.Header.Set("Content-Type", "application/json")
	setSessionHeaders(request, session)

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

func setSessionHeaders(request *http.Request, session Session) {
	request.Header.Set("Authorization", "Bearer "+webBearerToken)
	request.Header.Set("Cookie", "auth_token="+session.AuthToken+"; ct0="+session.CT0)
	request.Header.Set("X-Csrf-Token", session.CT0)
	request.Header.Set("X-Twitter-Active-User", "yes")
	request.Header.Set("X-Twitter-Auth-Type", "OAuth2Session")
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

func (c *Client) tweetDetailURL(tweetID, cursor string) (string, error) {
	variables := map[string]any{
		"focalTweetId":                           tweetID,
		"referrer":                               "tweet",
		"with_rux_injections":                    false,
		"includePromotedContent":                 true,
		"rankingMode":                            "Relevance",
		"withCommunity":                          true,
		"withQuickPromoteEligibilityTweetFields": true,
		"withBirdwatchNotes":                     true,
		"withVoice":                              true,
		"count":                                  20,
	}
	if cursor != "" {
		variables["cursor"] = cursor
	}
	variablesJSON, err := json.Marshal(variables)
	if err != nil {
		return "", fmt.Errorf("encode TweetDetail variables: %w", err)
	}
	features, err := json.Marshal(map[string]bool{
		"responsive_web_graphql_timeline_navigation_enabled": true,
		"longform_notetweets_consumption_enabled":            true,
		"view_counts_everywhere_api_enabled":                 true,
	})
	if err != nil {
		return "", fmt.Errorf("encode TweetDetail features: %w", err)
	}
	fieldToggles, err := json.Marshal(map[string]bool{
		"withArticleRichContentState":   true,
		"withArticlePlainText":          false,
		"withGrokAnalyze":               false,
		"withDisallowedReplyControls":   false,
	})
	if err != nil {
		return "", fmt.Errorf("encode TweetDetail fieldToggles: %w", err)
	}

	endpoint := c.baseURL + "/i/api/graphql/" + tweetDetailQuery + "/TweetDetail"
	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parse TweetDetail endpoint: %w", err)
	}
	query := parsed.Query()
	query.Set("variables", string(variablesJSON))
	query.Set("features", string(features))
	query.Set("fieldToggles", string(fieldToggles))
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

type tweetDetailResponse struct {
	Data struct {
		ThreadedConversation struct {
			Instructions []timelineInstruction `json:"instructions"`
		} `json:"threaded_conversation_with_injections_v2"`
	} `json:"data"`
}

type timelineInstruction struct {
	Entries []timelineEntry `json:"entries"`
}

type timelineEntry struct {
	Content timelineEntryContent `json:"content"`
}

type timelineEntryContent struct {
	ItemContent tweetItemContent `json:"itemContent"`
	Items       []nestedTimelineItem `json:"items"`
	CursorType  string               `json:"cursorType"`
	Value       string               `json:"value"`
}

type nestedTimelineItem struct {
	Item struct {
		ItemContent tweetItemContent `json:"itemContent"`
	} `json:"item"`
}

type tweetItemContent struct {
	TweetResults struct {
		Result *graphQLTweet `json:"result"`
	} `json:"tweet_results"`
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
		Entities      struct {
			URLs []graphQLURL `json:"urls"`
		} `json:"entities"`
		Extended struct {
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

type graphQLURL struct {
	URL         string `json:"url"`
	ExpandedURL string `json:"expanded_url"`
	DisplayURL  string `json:"display_url"`
	Indices     []int  `json:"indices"`
}

type graphQLMedia struct {
	Type        string `json:"type"`
	Image       string `json:"media_url_https"`
	URL         string `json:"url"`
	ExpandedURL string `json:"expanded_url"`
	DisplayURL  string `json:"display_url"`
	Indices     []int  `json:"indices"`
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

func (payload tweetDetailResponse) page(focalTweetID string) ConversationPage {
	var page ConversationPage
	var allNonFocal []domain.Post
	var afterFocal []domain.Post
	seenFocal := false

	consider := func(tweet *graphQLTweet) {
		if tweet == nil {
			return
		}
		post := tweet.post()
		if post.ID == "" {
			return
		}
		if post.ID == focalTweetID {
			seenFocal = true
			return
		}
		allNonFocal = append(allNonFocal, post)
		if seenFocal {
			afterFocal = append(afterFocal, post)
		}
	}

	for _, instruction := range payload.Data.ThreadedConversation.Instructions {
		for _, entry := range instruction.Entries {
			if entry.Content.CursorType == "Bottom" && entry.Content.Value != "" {
				page.NextCursor = entry.Content.Value
			}
			consider(entry.Content.ItemContent.TweetResults.Result)
			for _, nested := range entry.Content.Items {
				consider(nested.Item.ItemContent.TweetResults.Result)
			}
		}
	}

	if seenFocal {
		page.Posts = afterFocal
	} else {
		// Focal missing from payload: keep prior "all non-focal" behavior for root fixtures.
		page.Posts = allNonFocal
	}
	return page
}

func (tweet *graphQLTweet) post() domain.Post {
	for tweet.Legacy.RetweetedStatus.Result != nil {
		tweet = tweet.Legacy.RetweetedStatus.Result
	}

	text := tweet.Legacy.FullText
	if noteText := tweet.NoteTweet.Results.Result.Text; noteText != "" {
		text = noteText
	}
	screenName := tweet.Core.UserResults.Result.Legacy.ScreenName
	handle := screenName
	if handle != "" && !strings.HasPrefix(handle, "@") {
		handle = "@" + handle
	}
	post := domain.Post{
		ID:           tweet.ID,
		DisplayName:  tweet.Core.UserResults.Result.Legacy.Name,
		Handle:       handle,
		RelativeTime: relativeTime(tweet.Legacy.CreatedAt, time.Now()),
		Text:         text,
		LikeCount:    tweet.Legacy.FavoriteCount,
		ReplyCount:   tweet.Legacy.ReplyCount,
		Liked:        tweet.Legacy.Favorited,
		URL:          "https://x.com/" + screenName + "/status/" + tweet.ID,
	}
	mediaShort := make(map[string]bool)
	for _, media := range tweet.Legacy.Extended.Media {
		if media.Type == "photo" && media.Image != "" {
			post.MediaURLs = append(post.MediaURLs, media.Image)
		}
		if media.URL != "" {
			mediaShort[media.URL] = true
		}
	}
	// Entity indices apply to legacy full_text; skip when note_tweet replaced the body.
	if text == tweet.Legacy.FullText {
		post.Links = mapBodyLinks(tweet.Legacy.Entities.URLs, mediaShort, len(post.MediaURLs) > 0)
	}
	return post
}

func mapBodyLinks(urls []graphQLURL, mediaShort map[string]bool, hasMedia bool) []domain.BodyLink {
	if len(urls) == 0 {
		return nil
	}
	links := make([]domain.BodyLink, 0, len(urls))
	for i, u := range urls {
		link := domain.BodyLink{
			URL:     u.URL,
			Display: u.DisplayURL,
			Target:  u.ExpandedURL,
		}
		if len(u.Indices) == 2 {
			link.Start, link.End = u.Indices[0], u.Indices[1]
		}
		if mediaShort[u.URL] {
			link.MediaTail = true
		} else if hasMedia && i == len(urls)-1 && isMediaExpandedURL(u.ExpandedURL) {
			// Last entity often is the Media card t.co when photos are attached.
			link.MediaTail = true
		}
		links = append(links, link)
	}
	return links
}

func isMediaExpandedURL(expanded string) bool {
	return strings.Contains(expanded, "/photo/") ||
		strings.Contains(expanded, "pic.twitter.com/") ||
		strings.Contains(expanded, "pic.x.com/")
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
