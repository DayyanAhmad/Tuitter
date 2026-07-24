# Review Task 01
BASE b8f141e94f9f852c2f8d34e5ff64f35aa472bb4d
HEAD 51ef493109ceedaafdee68371d688e92208e5e8d

51ef493 feat: load first-page replies under Detail

 internal/app/app.go                         |  10 +-
 internal/ui/detail_test.go                  | 127 +++++++++++++++++++++++
 internal/ui/model.go                        | 142 ++++++++++++++++++++++----
 internal/xclient/client.go                  | 152 ++++++++++++++++++++++++++--
 internal/xclient/client_test.go             |  87 ++++++++++++++++
 internal/xclient/testdata/tweet_detail.json | 131 ++++++++++++++++++++++++
 6 files changed, 619 insertions(+), 30 deletions(-)

diff --git a/internal/app/app.go b/internal/app/app.go
index 120db58..c112cd0 100644
--- a/internal/app/app.go
+++ b/internal/app/app.go
@@ -24,17 +24,17 @@ func Main(progName string) {
 	// Wipe any Kitty images left in this terminal from earlier broken runs.
 	fmt.Fprint(os.Stdout, "\x1b_Ga=d\x1b\\")
 
 	if err := RunReader(os.Stdin, os.Stdout, func(sess xclient.Session) (tea.Model, error) {
 		loader := timelineLoader{
 			client:  xclient.New(nil, ""),
 			session: sess,
 		}
-		program := tea.NewProgram(ui.NewLiveModel(nil, loader, loader), tea.WithAltScreen())
+		program := tea.NewProgram(ui.NewLiveModel(nil, loader, loader).WithRepliesLoader(loader), tea.WithAltScreen())
 		model, err := program.Run()
 		fmt.Fprint(os.Stdout, "\x1b_Ga=d\x1b\\")
 		return model, err
 	}, DefaultValidateSession); err != nil {
 		fmt.Fprintln(os.Stderr, progName+":", err)
 		os.Exit(1)
 	}
 }
@@ -132,8 +132,16 @@ type timelineLoader struct {
 
 func (l timelineLoader) LoadHomeTimeline(ctx context.Context) ([]domain.Post, error) {
 	return l.client.LoadHomeTimeline(ctx, l.session)
 }
 
 func (l timelineLoader) ToggleLike(ctx context.Context, postID string, liked bool) error {
 	return l.client.ToggleLike(ctx, l.session, postID, liked)
 }
+
+func (l timelineLoader) LoadReplies(ctx context.Context, postID string) ([]domain.Post, error) {
+	page, err := l.client.LoadTweetReplies(ctx, l.session, postID, "")
+	if err != nil {
+		return nil, err
+	}
+	return page.Posts, nil
+}
diff --git a/internal/ui/detail_test.go b/internal/ui/detail_test.go
index 30fc50c..9f00b69 100644
--- a/internal/ui/detail_test.go
+++ b/internal/ui/detail_test.go
@@ -1,11 +1,12 @@
 package ui
 
 import (
+	"context"
 	"strings"
 	"testing"
 
 	tea "github.com/charmbracelet/bubbletea"
 	"github.com/local/xeeting/internal/domain"
 )
 
 func TestEnterOpensDetailEscReturnsToTimeline(t *testing.T) {
@@ -98,8 +99,134 @@ func TestDetailLStillLikes(t *testing.T) {
 		t.Fatal("expected like cmd")
 	}
 	updated, _ = model.Update(cmd())
 	model = updated.(Model)
 	if !model.posts[0].Liked {
 		t.Fatal("like should remain after successful toggle")
 	}
 }
+
+func TestEnterShowsPostThenLoadingThenReplies(t *testing.T) {
+	replies := &fakeRepliesLoader{posts: []domain.Post{
+		{
+			ID: "r1", DisplayName: "Reply Author", Handle: "@reply",
+			RelativeTime: "2m", Text: "first reply body", LikeCount: 3, ReplyCount: 1,
+		},
+		{
+			ID: "r2", DisplayName: "Other", Handle: "@other",
+			RelativeTime: "1m", Text: "second reply body", LikeCount: 0, ReplyCount: 0,
+			MediaURLs: []string{"https://example.com/photo.jpg"},
+		},
+	}}
+	model := NewLiveModel([]domain.Post{{
+		ID: "focal", DisplayName: "Focal", Handle: "@focal",
+		RelativeTime: "1h", Text: "original post body", LikeCount: 10, ReplyCount: 2,
+		MediaURLs: []string{"https://example.com/1.jpg"},
+	}}, nil, fakeLikeToggler{}).WithRepliesLoader(replies)
+	// Avoid real media HTTP and Kitty clear in this replies-focused test.
+	model.fetcher = nil
+
+	updated, cmd := model.Update(tea.KeyMsg{Type: tea.KeyEnter})
+	model = updated.(Model)
+	if model.mode != modeDetail {
+		t.Fatalf("mode = %v, want detail", model.mode)
+	}
+	view := model.View()
+	if !strings.Contains(view, "original post body") {
+		t.Fatalf("Detail should show original Post immediately:\n%s", view)
+	}
+	if !strings.Contains(view, "Loading replies") {
+		t.Fatalf("Detail should show replies loading state:\n%s", view)
+	}
+	if strings.Contains(view, "first reply body") {
+		t.Fatalf("replies must not appear before async load finishes:\n%s", view)
+	}
+	if cmd == nil {
+		t.Fatal("expected replies load command on Enter")
+	}
+
+	msg := execCmd(cmd)
+	if replies.calledWith != "focal" {
+		t.Fatalf("LoadReplies called with %q, want focal", replies.calledWith)
+	}
+
+	updated, _ = model.Update(msg)
+	model = updated.(Model)
+	view = model.View()
+	if strings.Contains(view, "Loading replies") {
+		t.Fatalf("loading should clear after replies arrive:\n%s", view)
+	}
+	if !strings.Contains(view, "original post body") {
+		t.Fatalf("original Post must remain:\n%s", view)
+	}
+	focalPos := strings.Index(view, "original post body")
+	engagementPos := strings.Index(view, "Like 10")
+	replyPos := strings.Index(view, "first reply body")
+	if focalPos < 0 || engagementPos < 0 || replyPos < 0 {
+		t.Fatalf("missing layout pieces:\n%s", view)
+	}
+	if !(focalPos < engagementPos && engagementPos < replyPos) {
+		t.Fatalf("want header/body → engagement → replies order:\n%s", view)
+	}
+	if !strings.Contains(view, "Reply Author") || !strings.Contains(view, "@reply") {
+		t.Fatalf("reply chrome missing author:\n%s", view)
+	}
+	if !strings.Contains(view, "Like 3") || !strings.Contains(view, "Reply 1") {
+		t.Fatalf("reply engagement missing:\n%s", view)
+	}
+	if !strings.Contains(view, "second reply body") {
+		t.Fatalf("second reply missing:\n%s", view)
+	}
+	// Reply Media must stay text-only (no Kitty placeholder path for replies).
+	if strings.Contains(view, "U+") || strings.Contains(view, "\x1b_G") {
+		t.Fatalf("reply rows must not render Kitty Media:\n%s", view)
+	}
+}
+
+// execCmd runs a Cmd, expanding BatchMsg until a concrete Msg is returned.
+func execCmd(cmd tea.Cmd) tea.Msg {
+	if cmd == nil {
+		return nil
+	}
+	msg := cmd()
+	for {
+		batch, ok := msg.(tea.BatchMsg)
+		if !ok {
+			return msg
+		}
+		var next tea.Msg
+		for _, c := range batch {
+			if c == nil {
+				continue
+			}
+			got := c()
+			if _, isBatch := got.(tea.BatchMsg); isBatch {
+				next = got
+				break
+			}
+			if got != nil {
+				// Prefer repliesLoadedMsg when batched with media cmds.
+				if _, isReplies := got.(repliesLoadedMsg); isReplies {
+					return got
+				}
+				if next == nil {
+					next = got
+				}
+			}
+		}
+		msg = next
+		if msg == nil {
+			return nil
+		}
+	}
+}
+
+type fakeRepliesLoader struct {
+	posts      []domain.Post
+	err        error
+	calledWith string
+}
+
+func (l *fakeRepliesLoader) LoadReplies(_ context.Context, postID string) ([]domain.Post, error) {
+	l.calledWith = postID
+	return l.posts, l.err
+}
diff --git a/internal/ui/model.go b/internal/ui/model.go
index 704a59c..4ed411f 100644
--- a/internal/ui/model.go
+++ b/internal/ui/model.go
@@ -56,45 +56,54 @@ type TimelineLoader interface {
 }
 
 // LikeToggler toggles a Like on a Post. It lets the UI remain independent of
 // X's HTTP and Session details.
 type LikeToggler interface {
 	ToggleLike(context.Context, string, bool) error
 }
 
+// RepliesLoader loads the first page of replies for a Post under Detail.
+type RepliesLoader interface {
+	LoadReplies(context.Context, string) ([]domain.Post, error)
+}
+
 type viewMode int
 
 const (
 	modeTimeline viewMode = iota
 	modeDetail
 )
 
 // Model is the Reader state and its Focus.
 type Model struct {
-	posts       []domain.Post
-	focus       int
-	mode        viewMode
-	mediaIndex  int // Detail carousel index for the Focused Post
-	help        bool
-	loader      TimelineLoader
-	likeToggler LikeToggler
-	fetcher     mediaFetcher
-	seedKitty   func(transmit, placement string) tea.Cmd
-	urlActions  urlActions
-	loadErr     error
-	likeErr     error
-	urlErr      error
-	likePending bool
-	expired     bool
-	width       int
-	height      int
-	mediaGen    uint64
-	nextImageID uint32
-	media       map[string]activeMedia
+	posts          []domain.Post
+	focus          int
+	mode           viewMode
+	mediaIndex     int // Detail carousel index for the Focused Post
+	help           bool
+	loader         TimelineLoader
+	likeToggler    LikeToggler
+	repliesLoader  RepliesLoader
+	fetcher        mediaFetcher
+	seedKitty      func(transmit, placement string) tea.Cmd
+	urlActions     urlActions
+	loadErr        error
+	likeErr        error
+	urlErr         error
+	likePending    bool
+	expired        bool
+	width          int
+	height         int
+	mediaGen       uint64
+	nextImageID    uint32
+	media          map[string]activeMedia
+	replies        []domain.Post
+	repliesLoading bool
+	repliesGen     uint64
 }
 
 // NewModel creates a Reader with Focus on the first Post.
 func NewModel(posts []domain.Post) Model {
 	return Model{
 		posts:       posts,
 		urlActions:  defaultURLActions(),
 		seedKitty:   defaultSeedKitty,
@@ -112,16 +121,22 @@ func NewLiveModel(posts []domain.Post, loader TimelineLoader, likeToggler LikeTo
 		likeToggler: likeToggler,
 		fetcher:     newHTTPMediaFetcher(),
 		urlActions:  defaultURLActions(),
 		seedKitty:   defaultSeedKitty,
 		nextImageID: 100,
 	}
 }
 
+// WithRepliesLoader attaches a replies fetcher used when opening Detail.
+func (m Model) WithRepliesLoader(loader RepliesLoader) Model {
+	m.repliesLoader = loader
+	return m
+}
+
 func (m Model) Init() tea.Cmd {
 	return m.loadTimeline()
 }
 
 // Update applies provisional Reader keyboard bindings.
 func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 	if loaded, ok := msg.(timelineLoadedMsg); ok {
 		if errors.Is(loaded.err, xclient.ErrSessionExpired) {
@@ -131,16 +146,19 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 			m.loadErr = loaded.err
 			return m, nil
 		}
 		m.posts = loaded.posts
 		m.focus = 0
 		m.mediaIndex = 0
 		m.mode = modeTimeline
 		m.media = nil
+		m.replies = nil
+		m.repliesLoading = false
+		m.repliesGen++
 		m.loadErr = nil
 		return m.reloadMediaFresh()
 	}
 
 	if ready, ok := msg.(mediaReadyMsg); ok {
 		return m.applyMediaReady(ready)
 	}
 	if _, ok := msg.(kittySeededMsg); ok {
@@ -170,16 +188,33 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		return m, nil
 	}
 
 	if actioned, ok := msg.(urlActionedMsg); ok {
 		m.urlErr = actioned.err
 		return m, nil
 	}
 
+	if loaded, ok := msg.(repliesLoadedMsg); ok {
+		if loaded.gen != m.repliesGen {
+			return m, nil
+		}
+		if errors.Is(loaded.err, xclient.ErrSessionExpired) {
+			return m.expireSession(), tea.Quit
+		}
+		m.repliesLoading = false
+		if loaded.err != nil {
+			// Task 02 covers empty/error UI; keep replies empty on failure for now.
+			m.replies = nil
+			return m, nil
+		}
+		m.replies = loaded.posts
+		return m, nil
+	}
+
 	if size, ok := msg.(tea.WindowSizeMsg); ok {
 		m.width = size.Width
 		m.height = size.Height
 		m.media = nil
 		return m.reloadMediaFresh()
 	}
 
 	key, ok := msg.(tea.KeyMsg)
@@ -199,23 +234,33 @@ func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
 		return m, tea.Quit
 	case "?":
 		m.help = !m.help
 	case "enter":
 		if m.mode == modeTimeline && len(m.posts) > 0 {
 			m.mode = modeDetail
 			m.mediaIndex = 0
 			m.media = nil
-			return m.reloadMediaFresh()
+			m.replies = nil
+			m.repliesLoading = m.repliesLoader != nil
+			m.repliesGen++
+			gen := m.repliesGen
+			postID := m.posts[m.focus].ID
+			var mediaCmd tea.Cmd
+			m, mediaCmd = m.reloadMediaFresh()
+			return m, tea.Batch(mediaCmd, m.loadReplies(postID, gen))
 		}
 	case "esc":
 		if m.mode == modeDetail {
 			m.mode = modeTimeline
 			m.mediaIndex = 0
 			m.media = nil
+			m.replies = nil
+			m.repliesLoading = false
+			m.repliesGen++
 			return m.reloadMediaFresh()
 		}
 	case "n":
 		if m.mode == modeDetail {
 			m.cycleMedia(1)
 			m.media = nil
 			return m.reloadMediaFresh()
 		}
@@ -364,17 +409,50 @@ func (m Model) helpText() string {
 	}
 	return "reader keys\n\nj / ↓  next Post\nk / ↑  previous Post\nenter  open Detail\nl      like/unlike Focused Post\no      open Focused Post URL\ny      copy Focused Post URL\nr      refresh Timeline\n?      close help\nq      quit"
 }
 
 func (m Model) detailView() string {
 	if len(m.posts) == 0 || m.focus < 0 || m.focus >= len(m.posts) {
 		return metaStyle.Render("No Post")
 	}
-	return m.postView(m.posts[m.focus], true)
+	view := m.postView(m.posts[m.focus], true)
+	view += "\n\n" + m.repliesSection()
+	return view
+}
+
+func (m Model) repliesSection() string {
+	if m.repliesLoading {
+		return metaStyle.Render("  Loading replies…")
+	}
+	if len(m.replies) == 0 {
+		return ""
+	}
+	var b strings.Builder
+	for i, reply := range m.replies {
+		if i > 0 {
+			b.WriteString("\n\n")
+		}
+		b.WriteString(m.replyRowView(reply))
+	}
+	return b.String()
+}
+
+func (m Model) replyRowView(post domain.Post) string {
+	header := fmt.Sprintf("  %s  %s  %s",
+		nameStyle.Render(post.DisplayName),
+		handleStyle.Render(post.Handle),
+		metaStyle.Render(post.RelativeTime),
+	)
+	likeLabel := "Like"
+	if post.Liked {
+		likeLabel = "Liked"
+	}
+	engagement := metaStyle.Render(fmt.Sprintf("%s %d · Reply %d", likeLabel, post.LikeCount, post.ReplyCount))
+	return header + "\n" + m.postBody(post.Text) + "\n  " + engagement
 }
 
 // visibleRange returns the inclusive-exclusive Post slice for the current page.
 // Packs Posts around Focus until the terminal height is filled.
 func (m Model) visibleRange() (start, end int) {
 	n := len(m.posts)
 	if n == 0 {
 		return 0, 0
@@ -444,16 +522,22 @@ func (m Model) estimatePostLines(index int) int {
 	return lines
 }
 
 type timelineLoadedMsg struct {
 	posts []domain.Post
 	err   error
 }
 
+type repliesLoadedMsg struct {
+	posts []domain.Post
+	err   error
+	gen   uint64
+}
+
 type likeToggledMsg struct {
 	postID string
 	liked  bool
 	err    error
 }
 
 type urlActionedMsg struct {
 	err error
@@ -464,16 +548,27 @@ func (m Model) loadTimeline() tea.Cmd {
 		return nil
 	}
 	return func() tea.Msg {
 		posts, err := m.loader.LoadHomeTimeline(context.Background())
 		return timelineLoadedMsg{posts: posts, err: err}
 	}
 }
 
+func (m Model) loadReplies(postID string, gen uint64) tea.Cmd {
+	if m.repliesLoader == nil {
+		return nil
+	}
+	loader := m.repliesLoader
+	return func() tea.Msg {
+		posts, err := loader.LoadReplies(context.Background(), postID)
+		return repliesLoadedMsg{posts: posts, err: err, gen: gen}
+	}
+}
+
 func (m Model) toggleLike(postID string, liked bool) tea.Cmd {
 	return func() tea.Msg {
 		err := m.likeToggler.ToggleLike(context.Background(), postID, liked)
 		return likeToggledMsg{postID: postID, liked: liked, err: err}
 	}
 }
 
 func (m Model) runURLAction(action func(string) error) (tea.Model, tea.Cmd) {
@@ -499,16 +594,19 @@ func (m Model) runURLAction(action func(string) error) (tea.Model, tea.Cmd) {
 }
 
 func (m Model) expireSession() Model {
 	m.posts = nil
 	m.focus = 0
 	m.mode = modeTimeline
 	m.mediaIndex = 0
 	m.media = nil
+	m.replies = nil
+	m.repliesLoading = false
+	m.repliesGen++
 	m.loadErr = nil
 	m.likeErr = nil
 	m.urlErr = nil
 	m.likePending = false
 	m.expired = true
 	return m
 }
 
diff --git a/internal/xclient/client.go b/internal/xclient/client.go
index edabf19..23bd115 100644
--- a/internal/xclient/client.go
+++ b/internal/xclient/client.go
@@ -12,21 +12,28 @@ import (
 	"time"
 
 	"github.com/local/xeeting/internal/domain"
 )
 
 const (
 	defaultBaseURL       = "https://x.com"
 	homeTimelineQuery    = "c-CzHF1LboFilMpsx4ZCrQ"
+	tweetDetailQuery     = "xd_EMdYvB9hfZsZ6Idri0w"
 	favoriteTweetQuery   = "lI07N6Otwv1PhnEgXILM7A"
 	unfavoriteTweetQuery = "ZYKSe-w7KEslx3JhSIk5LA"
 	webBearerToken       = "AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3D1Zv7ttfk8LF81IUq16cHjhLTvJu4FA33AGWWjCpTnA"
 )
 
+// ConversationPage is one page of replies under a Post (API default order).
+type ConversationPage struct {
+	Posts      []domain.Post
+	NextCursor string
+}
+
 // ErrSessionExpired indicates that X rejected the supplied Session.
 var ErrSessionExpired = errors.New("session expired")
 
 // Session is the browser-cookie pair X requires for authenticated web requests.
 type Session struct {
 	AuthToken string
 	CT0       string
 }
@@ -80,16 +87,51 @@ func (c *Client) LoadHomeTimeline(ctx context.Context, session Session) ([]domai
 	var payload homeTimelineResponse
 	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
 		return nil, fmt.Errorf("decode home Timeline response: %w", err)
 	}
 
 	return payload.posts(), nil
 }
 
+// LoadTweetReplies loads one page of replies for the given Post via TweetDetail.
+// Pass an empty cursor for the first page; a non-empty cursor requests the next page.
+func (c *Client) LoadTweetReplies(ctx context.Context, session Session, tweetID, cursor string) (ConversationPage, error) {
+	endpoint, err := c.tweetDetailURL(tweetID, cursor)
+	if err != nil {
+		return ConversationPage{}, err
+	}
+
+	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
+	if err != nil {
+		return ConversationPage{}, fmt.Errorf("create TweetDetail request: %w", err)
+	}
+	setSessionHeaders(request, session)
+
+	response, err := c.httpClient.Do(request)
+	if err != nil {
+		return ConversationPage{}, fmt.Errorf("load TweetDetail: %w", err)
+	}
+	defer response.Body.Close()
+
+	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
+		return ConversationPage{}, ErrSessionExpired
+	}
+	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
+		return ConversationPage{}, fmt.Errorf("load TweetDetail: unexpected HTTP status %s", response.Status)
+	}
+
+	var payload tweetDetailResponse
+	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
+		return ConversationPage{}, fmt.Errorf("decode TweetDetail response: %w", err)
+	}
+
+	return payload.page(tweetID), nil
+}
+
 // ToggleLike likes a Post when liked is false and unlikes it when liked is true.
 func (c *Client) ToggleLike(ctx context.Context, session Session, postID string, liked bool) error {
 	queryID := favoriteTweetQuery
 	operationName := "FavoriteTweet"
 	variables := map[string]any{"tweet_id": postID}
 	if liked {
 		queryID = unfavoriteTweetQuery
 		operationName = "UnfavoriteTweet"
@@ -161,38 +203,110 @@ func (c *Client) homeTimelineURL() (string, error) {
 	}
 	query := parsed.Query()
 	query.Set("variables", string(variables))
 	query.Set("features", string(features))
 	parsed.RawQuery = query.Encode()
 	return parsed.String(), nil
 }
 
+func (c *Client) tweetDetailURL(tweetID, cursor string) (string, error) {
+	variables := map[string]any{
+		"focalTweetId":                           tweetID,
+		"referrer":                               "tweet",
+		"with_rux_injections":                    false,
+		"includePromotedContent":                 true,
+		"rankingMode":                            "Relevance",
+		"withCommunity":                          true,
+		"withQuickPromoteEligibilityTweetFields": true,
+		"withBirdwatchNotes":                     true,
+		"withVoice":                              true,
+		"count":                                  20,
+	}
+	if cursor != "" {
+		variables["cursor"] = cursor
+	}
+	variablesJSON, err := json.Marshal(variables)
+	if err != nil {
+		return "", fmt.Errorf("encode TweetDetail variables: %w", err)
+	}
+	features, err := json.Marshal(map[string]bool{
+		"responsive_web_graphql_timeline_navigation_enabled": true,
+		"longform_notetweets_consumption_enabled":            true,
+		"view_counts_everywhere_api_enabled":                 true,
+	})
+	if err != nil {
+		return "", fmt.Errorf("encode TweetDetail features: %w", err)
+	}
+	fieldToggles, err := json.Marshal(map[string]bool{
+		"withArticleRichContentState":   true,
+		"withArticlePlainText":          false,
+		"withGrokAnalyze":               false,
+		"withDisallowedReplyControls":   false,
+	})
+	if err != nil {
+		return "", fmt.Errorf("encode TweetDetail fieldToggles: %w", err)
+	}
+
+	endpoint := c.baseURL + "/i/api/graphql/" + tweetDetailQuery + "/TweetDetail"
+	parsed, err := url.Parse(endpoint)
+	if err != nil {
+		return "", fmt.Errorf("parse TweetDetail endpoint: %w", err)
+	}
+	query := parsed.Query()
+	query.Set("variables", string(variablesJSON))
+	query.Set("features", string(features))
+	query.Set("fieldToggles", string(fieldToggles))
+	parsed.RawQuery = query.Encode()
+	return parsed.String(), nil
+}
+
 type homeTimelineResponse struct {
 	Data struct {
 		Home struct {
 			Timeline struct {
 				Instructions []timelineInstruction `json:"instructions"`
 			} `json:"home_timeline_urt"`
 		} `json:"home"`
 	} `json:"data"`
 }
 
+type tweetDetailResponse struct {
+	Data struct {
+		ThreadedConversation struct {
+			Instructions []timelineInstruction `json:"instructions"`
+		} `json:"threaded_conversation_with_injections_v2"`
+	} `json:"data"`
+}
+
 type timelineInstruction struct {
 	Entries []timelineEntry `json:"entries"`
 }
 
 type timelineEntry struct {
-	Content struct {
-		ItemContent struct {
-			TweetResults struct {
-				Result *graphQLTweet `json:"result"`
-			} `json:"tweet_results"`
-		} `json:"itemContent"`
-	} `json:"content"`
+	Content timelineEntryContent `json:"content"`
+}
+
+type timelineEntryContent struct {
+	ItemContent tweetItemContent `json:"itemContent"`
+	Items       []nestedTimelineItem `json:"items"`
+	CursorType  string               `json:"cursorType"`
+	Value       string               `json:"value"`
+}
+
+type nestedTimelineItem struct {
+	Item struct {
+		ItemContent tweetItemContent `json:"itemContent"`
+	} `json:"item"`
+}
+
+type tweetItemContent struct {
+	TweetResults struct {
+		Result *graphQLTweet `json:"result"`
+	} `json:"tweet_results"`
 }
 
 type graphQLTweet struct {
 	ID   string `json:"rest_id"`
 	Core struct {
 		UserResults struct {
 			Result struct {
 				Legacy graphQLUser `json:"legacy"`
@@ -238,16 +352,40 @@ func (payload homeTimelineResponse) posts() []domain.Post {
 			if tweet := entry.Content.ItemContent.TweetResults.Result; tweet != nil {
 				posts = append(posts, tweet.post())
 			}
 		}
 	}
 	return posts
 }
 
+func (payload tweetDetailResponse) page(focalTweetID string) ConversationPage {
+	var page ConversationPage
+	for _, instruction := range payload.Data.ThreadedConversation.Instructions {
+		for _, entry := range instruction.Entries {
+			if entry.Content.CursorType == "Bottom" && entry.Content.Value != "" {
+				page.NextCursor = entry.Content.Value
+			}
+			if tweet := entry.Content.ItemContent.TweetResults.Result; tweet != nil {
+				if post := tweet.post(); post.ID != "" && post.ID != focalTweetID {
+					page.Posts = append(page.Posts, post)
+				}
+			}
+			for _, nested := range entry.Content.Items {
+				if tweet := nested.Item.ItemContent.TweetResults.Result; tweet != nil {
+					if post := tweet.post(); post.ID != "" && post.ID != focalTweetID {
+						page.Posts = append(page.Posts, post)
+					}
+				}
+			}
+		}
+	}
+	return page
+}
+
 func (tweet *graphQLTweet) post() domain.Post {
 	for tweet.Legacy.RetweetedStatus.Result != nil {
 		tweet = tweet.Legacy.RetweetedStatus.Result
 	}
 
 	text := tweet.Legacy.FullText
 	if noteText := tweet.NoteTweet.Results.Result.Text; noteText != "" {
 		text = noteText
diff --git a/internal/xclient/client_test.go b/internal/xclient/client_test.go
index ca79b28..0cf8770 100644
--- a/internal/xclient/client_test.go
+++ b/internal/xclient/client_test.go
@@ -171,8 +171,95 @@ func TestToggleLikeMapsAuthFailureToSessionExpired(t *testing.T) {
 
 			err := New(server.Client(), server.URL).ToggleLike(context.Background(), Session{}, "post-id", false)
 			if !errors.Is(err, ErrSessionExpired) {
 				t.Fatalf("error = %v, want ErrSessionExpired", err)
 			}
 		})
 	}
 }
+
+func TestLoadTweetRepliesMapsFixtureAndAuthenticatesRequest(t *testing.T) {
+	fixture, err := os.ReadFile("testdata/tweet_detail.json")
+	if err != nil {
+		t.Fatal(err)
+	}
+
+	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
+		if !strings.HasPrefix(r.URL.Path, "/i/api/graphql/") || !strings.HasSuffix(r.URL.Path, "/TweetDetail") {
+			t.Fatalf("path = %q, want TweetDetail GraphQL path", r.URL.Path)
+		}
+		if got := r.Header.Get("Authorization"); !strings.HasPrefix(got, "Bearer ") {
+			t.Errorf("Authorization = %q, want Bearer token", got)
+		}
+		if got := r.Header.Get("X-Csrf-Token"); got != "csrf-value" {
+			t.Errorf("X-Csrf-Token = %q, want %q", got, "csrf-value")
+		}
+		if got := r.Header.Get("Cookie"); got != "auth_token=session-token; ct0=csrf-value" {
+			t.Errorf("Cookie = %q", got)
+		}
+		variables := r.URL.Query().Get("variables")
+		if !strings.Contains(variables, `"focalTweetId":"100"`) {
+			t.Errorf("variables = %q, want focalTweetId 100", variables)
+		}
+		w.Header().Set("Content-Type", "application/json")
+		_, _ = w.Write(fixture)
+	}))
+	defer server.Close()
+
+	page, err := New(server.Client(), server.URL).LoadTweetReplies(
+		context.Background(),
+		Session{AuthToken: "session-token", CT0: "csrf-value"},
+		"100",
+		"",
+	)
+	if err != nil {
+		t.Fatal(err)
+	}
+
+	if page.NextCursor != "conversation-cursor" {
+		t.Errorf("NextCursor = %q, want conversation-cursor", page.NextCursor)
+	}
+	if len(page.Posts) != 2 {
+		t.Fatalf("got %d replies, want 2 (focal tweet excluded)", len(page.Posts))
+	}
+
+	first := page.Posts[0]
+	if first.ID != "101" || first.DisplayName != "Author B" || first.Handle != "@authorb" {
+		t.Errorf("first identity = %+v", first)
+	}
+	if first.Text != "reply tweet" || first.LikeCount != 5 || first.ReplyCount != 0 || !first.Liked {
+		t.Errorf("first content = %+v", first)
+	}
+	if first.URL != "https://x.com/authorb/status/101" {
+		t.Errorf("first URL = %q", first.URL)
+	}
+	if first.RelativeTime == "" {
+		t.Error("first RelativeTime is empty")
+	}
+
+	second := page.Posts[1]
+	if second.ID != "102" || second.DisplayName != "Author C" || second.Handle != "@authorc" {
+		t.Errorf("second identity = %+v", second)
+	}
+	if second.Text != "second reply" || second.LikeCount != 2 || second.ReplyCount != 1 {
+		t.Errorf("second content = %+v", second)
+	}
+	if len(second.MediaURLs) != 1 || second.MediaURLs[0] != "https://pbs.twimg.com/reply-photo.jpg" {
+		t.Errorf("second MediaURLs = %#v", second.MediaURLs)
+	}
+}
+
+func TestLoadTweetRepliesMapsAuthFailureToSessionExpired(t *testing.T) {
+	for _, status := range []int{http.StatusUnauthorized, http.StatusForbidden} {
+		t.Run(http.StatusText(status), func(t *testing.T) {
+			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
+				w.WriteHeader(status)
+			}))
+			defer server.Close()
+
+			_, err := New(server.Client(), server.URL).LoadTweetReplies(context.Background(), Session{}, "100", "")
+			if !errors.Is(err, ErrSessionExpired) {
+				t.Fatalf("error = %v, want ErrSessionExpired", err)
+			}
+		})
+	}
+}
diff --git a/internal/xclient/testdata/tweet_detail.json b/internal/xclient/testdata/tweet_detail.json
new file mode 100644
index 0000000..0e8e47b
--- /dev/null
+++ b/internal/xclient/testdata/tweet_detail.json
@@ -0,0 +1,131 @@
+{
+  "data": {
+    "threaded_conversation_with_injections_v2": {
+      "instructions": [
+        {
+          "type": "TimelineAddEntries",
+          "entries": [
+            {
+              "entryId": "conversation-thread",
+              "content": {
+                "items": [
+                  {
+                    "item": {
+                      "itemContent": {
+                        "tweet_results": {
+                          "result": {
+                            "__typename": "Tweet",
+                            "rest_id": "100",
+                            "core": {
+                              "user_results": {
+                                "result": {
+                                  "legacy": {
+                                    "name": "Author A",
+                                    "screen_name": "authora"
+                                  }
+                                }
+                              }
+                            },
+                            "legacy": {
+                              "full_text": "root tweet",
+                              "created_at": "Sat Mar 08 12:10:00 +0000 2026",
+                              "favorite_count": 100,
+                              "reply_count": 2,
+                              "favorited": false,
+                              "extended_entities": {
+                                "media": [
+                                  {
+                                    "type": "photo",
+                                    "media_url_https": "https://pbs.twimg.com/root.jpg"
+                                  }
+                                ]
+                              }
+                            }
+                          }
+                        }
+                      }
+                    }
+                  },
+                  {
+                    "item": {
+                      "itemContent": {
+                        "tweet_results": {
+                          "result": {
+                            "__typename": "Tweet",
+                            "rest_id": "101",
+                            "core": {
+                              "user_results": {
+                                "result": {
+                                  "legacy": {
+                                    "name": "Author B",
+                                    "screen_name": "authorb"
+                                  }
+                                }
+                              }
+                            },
+                            "legacy": {
+                              "full_text": "reply tweet",
+                              "created_at": "Sat Mar 08 12:12:00 +0000 2026",
+                              "favorite_count": 5,
+                              "reply_count": 0,
+                              "favorited": true
+                            }
+                          }
+                        }
+                      }
+                    }
+                  },
+                  {
+                    "item": {
+                      "itemContent": {
+                        "tweet_results": {
+                          "result": {
+                            "__typename": "Tweet",
+                            "rest_id": "102",
+                            "core": {
+                              "user_results": {
+                                "result": {
+                                  "legacy": {
+                                    "name": "Author C",
+                                    "screen_name": "authorc"
+                                  }
+                                }
+                              }
+                            },
+                            "legacy": {
+                              "full_text": "second reply",
+                              "created_at": "Sat Mar 08 12:15:00 +0000 2026",
+                              "favorite_count": 2,
+                              "reply_count": 1,
+                              "favorited": false,
+                              "extended_entities": {
+                                "media": [
+                                  {
+                                    "type": "photo",
+                                    "media_url_https": "https://pbs.twimg.com/reply-photo.jpg"
+                                  }
+                                ]
+                              }
+                            }
+                          }
+                        }
+                      }
+                    }
+                  }
+                ]
+              }
+            },
+            {
+              "entryId": "cursor-bottom",
+              "content": {
+                "entryType": "TimelineTimelineCursor",
+                "cursorType": "Bottom",
+                "value": "conversation-cursor"
+              }
+            }
+          ]
+        }
+      ]
+    }
+  }
+}
