package ui

import (
	"fmt"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
)

var canonicalPostURL = regexp.MustCompile(`^https://x\.com/[^/]+/status/\d+/?$`)

type urlActions struct {
	open func(string) error
	copy func(string) error
}

func defaultURLActions() urlActions {
	return urlActions{
		open: func(postURL string) error {
			return exec.Command("xdg-open", postURL).Start()
		},
		copy: copyToClipboard,
	}
}

func validPostURL(rawURL string) (string, error) {
	postURL := strings.TrimSpace(rawURL)
	parsed, err := url.ParseRequestURI(postURL)
	if err != nil || parsed.Scheme != "https" || parsed.Host != "x.com" || !canonicalPostURL.MatchString(postURL) {
		return "", fmt.Errorf("Focused Post has no valid Post URL")
	}
	return postURL, nil
}

func copyToClipboard(postURL string) error {
	commands := [][]string{
		{"wl-copy"},
		{"xclip", "-selection", "clipboard"},
	}

	var lastErr error
	for _, command := range commands {
		cmd := exec.Command(command[0], command[1:]...)
		cmd.Stdin = strings.NewReader(postURL)
		if err := cmd.Run(); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	return fmt.Errorf("copy Post URL to clipboard: %w", lastErr)
}
