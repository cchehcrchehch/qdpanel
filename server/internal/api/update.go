package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type releaseInfo struct {
	TagName     string
	Name        string
	Body        string
	URL         string
	PublishedAt string
	Source      string
}

const (
	giteeReleaseAPI  = "https://gitee.com/api/v5/repos/Sddccce/qdpanel/releases/latest"
	githubReleaseAPI = "https://api.github.com/repos/cchehcrchehch/qdpanel/releases/latest"
)

func fetchLatestRelease() (releaseInfo, error) {
	client := &http.Client{Timeout: 10 * time.Second}

	type giteeRelease struct {
		TagName   string `json:"tag_name"`
		Name      string `json:"name"`
		Body      string `json:"body"`
		HTMLURL   string `json:"html_url"`
		CreatedAt string `json:"created_at"`
	}
	if resp, err := client.Get(giteeReleaseAPI); err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == 200 {
			var g giteeRelease
			if json.NewDecoder(resp.Body).Decode(&g) == nil && g.TagName != "" {
				return releaseInfo{g.TagName, g.Name, g.Body, g.HTMLURL, g.CreatedAt, "gitee"}, nil
			}
		}
	}

	req, err := http.NewRequest(http.MethodGet, githubReleaseAPI, nil)
	if err != nil {
		return releaseInfo{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "QdPanel")
	if resp, err := client.Do(req); err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == 200 {
			var g giteeRelease
			if json.NewDecoder(resp.Body).Decode(&g) == nil && g.TagName != "" {
				at := g.CreatedAt
				return releaseInfo{g.TagName, g.Name, g.Body, g.HTMLURL, at, "github"}, nil
			}
		}
	}
	return releaseInfo{}, errors.New("无法连接更新服务器（Gitee 与 GitHub 均不可达）")
}

func parseVersion(s string) []int {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	if i := strings.IndexAny(s, "-+"); i > 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		n, _ := strconv.Atoi(strings.TrimSpace(p))
		out = append(out, n)
	}
	return out
}

// compareVersion 返回 1 表示 latest 更新，0 相同，-1 表示当前更新
func compareVersion(current, latest string) int {
	a := parseVersion(current)
	b := parseVersion(latest)
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if y > x {
			return 1
		}
		if y < x {
			return -1
		}
	}
	return 0
}

func (a *App) handleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	rel, err := fetchLatestRelease()
	if err != nil {
		fail(w, http.StatusBadGateway, err.Error())
		return
	}
	cmp := compareVersion(Version, rel.TagName)
	ok(w, map[string]any{
		"current":      Version,
		"latest":       rel.TagName,
		"has_update":   cmp > 0,
		"notes":        rel.Body,
		"url":          rel.URL,
		"source":       rel.Source,
		"published_at": rel.PublishedAt,
	})
}
