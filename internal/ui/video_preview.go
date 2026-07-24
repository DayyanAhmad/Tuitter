package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/local/xeeting/internal/kittyimg"
)

const (
	videoPreviewFrames   = 12
	videoPreviewInterval = 120 * time.Millisecond
	videoPreviewMaxBytes = 32 << 20 // 32 MiB
)

type videoFramesReadyMsg struct {
	gen     uint64
	postID  string
	imageID uint32
	frames  [][]byte
	err     error
}

type videoTickMsg struct {
	gen uint64
}

type videoFrameSentMsg struct{}

// maybeStartVideoPreview begins silent in-thumb preview when Focus is on a
// Video Post whose poster Kitty slot is already seeded.
func (m Model) maybeStartVideoPreview(postID string) (Model, tea.Cmd) {
	if postID == "" || m.focus < 0 || m.focus >= len(m.posts) {
		return m, nil
	}
	post := m.posts[m.focus]
	if post.ID != postID {
		return m, nil
	}
	index := 0
	if m.mode == modeDetail {
		index = m.mediaIndex
	}
	if !post.HasVideoPreview(index) {
		return m, nil
	}
	playURL := post.MediaPlayURLs[index]
	am, ok := m.media[postID]
	if !ok || !am.ready || am.imageID == 0 || am.index != index {
		return m, nil
	}
	if m.videoPreviewPostID == postID && m.videoPreviewImageID == am.imageID && len(m.videoPreviewFrames) > 0 {
		return m, nil
	}

	m.videoPreviewGen++
	gen := m.videoPreviewGen
	m.videoPreviewPostID = ""
	m.videoPreviewImageID = 0
	m.videoPreviewFrames = nil
	m.videoPreviewIdx = 0
	imageID := am.imageID
	return m, func() tea.Msg {
		frames, err := extractVideoPreviewFrames(context.Background(), playURL)
		return videoFramesReadyMsg{
			gen:     gen,
			postID:  postID,
			imageID: imageID,
			frames:  frames,
			err:     err,
		}
	}
}

func (m Model) applyVideoFramesReady(msg videoFramesReadyMsg) (Model, tea.Cmd) {
	if msg.gen != m.videoPreviewGen {
		return m, nil
	}
	if m.focus < 0 || m.focus >= len(m.posts) || m.posts[m.focus].ID != msg.postID {
		return m, nil
	}
	am, ok := m.media[msg.postID]
	if !ok || !am.ready || am.imageID != msg.imageID {
		return m, nil
	}
	if msg.err != nil || len(msg.frames) == 0 {
		return m, nil
	}
	m.videoPreviewPostID = msg.postID
	m.videoPreviewImageID = msg.imageID
	m.videoPreviewFrames = msg.frames
	m.videoPreviewIdx = 0
	return m, m.sendVideoFrame(0)
}

func (m Model) applyVideoTick(msg videoTickMsg) (Model, tea.Cmd) {
	if msg.gen != m.videoPreviewGen || m.videoPreviewPostID == "" || len(m.videoPreviewFrames) == 0 {
		return m, nil
	}
	m.videoPreviewIdx = (m.videoPreviewIdx + 1) % len(m.videoPreviewFrames)
	return m, m.sendVideoFrame(m.videoPreviewIdx)
}

func (m Model) sendVideoFrame(idx int) tea.Cmd {
	if idx < 0 || idx >= len(m.videoPreviewFrames) || m.videoPreviewImageID == 0 {
		return nil
	}
	tx, err := kittyimg.TransmitPNG(m.videoPreviewFrames[idx], m.videoPreviewImageID)
	if err != nil {
		return nil
	}
	gen := m.videoPreviewGen
	return tea.Batch(func() tea.Msg {
		fmt.Fprint(os.Stdout, tx)
		return videoFrameSentMsg{}
	}, tea.Tick(videoPreviewInterval, func(time.Time) tea.Msg {
		return videoTickMsg{gen: gen}
	}))
}

// stopVideoPreview cancels in-flight extraction/ticks and restores the poster
// bytes for the previewed Kitty image id when still available.
func (m Model) stopVideoPreview() Model {
	postID := m.videoPreviewPostID
	imageID := m.videoPreviewImageID
	m.videoPreviewGen++
	m.videoPreviewPostID = ""
	m.videoPreviewImageID = 0
	m.videoPreviewFrames = nil
	m.videoPreviewIdx = 0
	if postID == "" || imageID == 0 {
		return m
	}
	if am, ok := m.media[postID]; ok && am.ready && am.imageID == imageID && am.transmit != "" {
		fmt.Fprint(os.Stdout, am.transmit)
	}
	return m
}

func extractVideoPreviewFrames(ctx context.Context, playURL string) ([][]byte, error) {
	if playURL == "" {
		return nil, fmt.Errorf("empty play url")
	}
	mp4, err := downloadVideoBytes(ctx, playURL, videoPreviewMaxBytes)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "xeeting-video-preview-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	inPath := filepath.Join(dir, "in.mp4")
	if err := os.WriteFile(inPath, mp4, 0o600); err != nil {
		return nil, err
	}
	outPattern := filepath.Join(dir, "frame-%02d.png")
	cmd := exec.CommandContext(ctx, "ffmpeg",
		"-hide_banner", "-loglevel", "error",
		"-y", "-i", inPath,
		"-vf", "fps=4",
		"-frames:v", fmt.Sprintf("%d", videoPreviewFrames),
		outPattern,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("ffmpeg: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	var frames [][]byte
	for i := 1; i <= videoPreviewFrames; i++ {
		path := filepath.Join(dir, fmt.Sprintf("frame-%02d.png", i))
		b, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				break
			}
			return nil, err
		}
		frames = append(frames, b)
	}
	if len(frames) == 0 {
		return nil, fmt.Errorf("no png frames extracted")
	}
	return frames, nil
}

func downloadVideoBytes(ctx context.Context, url string, maxBytes int) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 45 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("video fetch status %d", resp.StatusCode)
	}
	limited := io.LimitReader(resp.Body, int64(maxBytes)+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(data) > maxBytes {
		return nil, fmt.Errorf("video exceeds size limit")
	}
	return data, nil
}
