package auzzk

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"
)

type LiveStatus struct {
	Code    int `json:"code"`
	Content struct {
		Status        string   `json:"status"`
		LiveTokenList []string `json:"liveTokenList"`
	} `json:"content"`
}

type LiveDetail struct {
	Code    int `json:"code"`
	Content struct {
		LiveID           int64  `json:"liveId"`
		Title            string `json:"liveTitle"`
		Status           string `json:"status"`
		LivePlaybackJSON string `json:"livePlaybackJson"`
	} `json:"content"`
}

type EncodingTrack struct {
	EncodingTrackID string `json:"encodingTrackId"`
	Path            string `json:"path"`
	AudioOnly       bool   `json:"audioOnly"`
}

type MediaItem struct {
	MediaID       string          `json:"mediaId"`
	Protocol      string          `json:"protocol"`
	Path          string          `json:"path"`
	EncodingTrack []EncodingTrack `json:"encodingTrack"`
}

type PlaybackInfo struct {
	Media []MediaItem `json:"media"`
}

type Client struct {
	http      *http.Client
	channelID string
	deviceID  string
	authToken string
	LiveID    int64
	onHLS     func(string)
	quit      chan struct{}
}

func newUUID(prefix string) string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%s-%x", prefix, b)
}

func randomQuerySuffix() string {
	n, _ := rand.Int(rand.Reader, big.NewInt(99999))
	return fmt.Sprintf("%x", n.Int64())
}

func Connect(channelID string) (*Client, error) {
	jar, _ := cookiejar.New(&cookiejar.Options{
		PublicSuffixList: publicsuffix.List,
	})

	c := &Client{
		http:      &http.Client{Jar: jar, Timeout: 5 * time.Second},
		channelID: channelID,
		deviceID:  newUUID("device"),
		authToken: "anonymous-" + newUUID("token"),
		quit:      make(chan struct{}),
	}

	// 초기 쿠키 세션 확보
	req, _ := http.NewRequest("GET", "https://chzzk.naver.com/", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("User-Agent",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120 Safari/537.36")
	req.Header.Set("Referer", "https://chzzk.naver.com")
	req.Header.Set("Origin", "https://chzzk.naver.com")
	c.http.Do(req)

	// 라이브 상태 확인
	status, err := c.fetchLiveStatus()
	if err != nil {
		return nil, fmt.Errorf("live-status: %w", err)
	}
	if status.Content.Status != "OPEN" {
		return nil, fmt.Errorf("not live (status=%s)", status.Content.Status)
	}

	// 라이브 상세 정보
	detail, err := c.fetchDetail()
	if err != nil {
		return nil, fmt.Errorf("live-detail: %w", err)
	}
	c.LiveID = detail.Content.LiveID

	hls := extractAudioOnlyHLS(detail)
	if hls == "" {
		return nil, fmt.Errorf("failed to extract audioOnly HLS URL")
	}

	if c.onHLS != nil {
		c.onHLS(hls)
		log.Printf("[CONNECT] Immediate HLS stream: %s", hls)
	}

	log.Printf("[CONNECT] Connected to %s (liveID=%d)", channelID, c.LiveID)
	return c, nil
}

func (c *Client) Disconnect() {
	select {
	case <-c.quit:
	default:
		close(c.quit)
	}
}

func (c *Client) OnHLS(f func(string)) {
	c.onHLS = f
}

func (c *Client) Start() {
	go func() {
		var last string
		for {
			select {
			case <-c.quit:
				log.Println("[DISCONNECT] Client stopped")
				return
			default:
				detail, err := c.fetchDetail()
				if err != nil {
					time.Sleep(2 * time.Second)
					continue
				}
				hls := extractAudioOnlyHLS(detail)
				if hls != "" && hls != last && c.onHLS != nil {
					last = hls
					c.onHLS(hls)
				}
				time.Sleep(3 * time.Second)
			}
		}
	}()
}

func (c *Client) fetchLiveStatus() (LiveStatus, error) {
	var s LiveStatus
	url := fmt.Sprintf("https://api.chzzk.naver.com/polling/v3.1/channels/%s/live-status?dt=%s", c.channelID, randomQuerySuffix())
	err := c.do("GET", url, &s)
	return s, err
}

func (c *Client) fetchDetail() (LiveDetail, error) {
	var d LiveDetail
	url := fmt.Sprintf("https://api.chzzk.naver.com/service/v3/channels/%s/live-detail?dt=%s", c.channelID, randomQuerySuffix())
	err := c.do("GET", url, &d)
	return d, err
}

func extractAudioOnlyHLS(detail LiveDetail) string {
	var p PlaybackInfo
	if err := json.Unmarshal([]byte(detail.Content.LivePlaybackJSON), &p); err != nil {
		log.Printf("[ERROR] Failed to unmarshal playback JSON: %v", err)
		return ""
	}
	for _, m := range p.Media {
		if strings.EqualFold(m.Protocol, "HLS") {
			for _, t := range m.EncodingTrack {
				if t.AudioOnly ||
					strings.Contains(strings.ToLower(t.EncodingTrackID), "audio") ||
					strings.Contains(strings.ToLower(t.Path), "audio") {
					if strings.HasPrefix(t.Path, "http") {
						return t.Path
					}
				}
			}
		}
	}
	return ""
}

func (c *Client) do(method, urlPath string, out interface{}) error {
	req, _ := http.NewRequest(method, urlPath, nil)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Origin", "https://chzzk.naver.com")
	req.Header.Set("Referer", fmt.Sprintf("https://chzzk.naver.com/live/%s", c.channelID))
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("Front-Client-Platform-Type", "PC")
	req.Header.Set("Front-Client-Product-Type", "web")
	req.Header.Set("Deviceid", c.deviceID)
	req.Header.Set("Authorization", "Bearer "+c.authToken)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 && resp.StatusCode != 204 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %s: %s", resp.Status, string(body))
	}

	body, _ := io.ReadAll(resp.Body)
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("json decode error: %v", err)
		}
	}
	return nil
}
