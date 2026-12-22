package captcha

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"
	"time"

	"admin-system/internal/platform/cache"
	"admin-system/internal/shared/utils"
)

const (
	codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codeLength   = 4
	defaultTTL   = 5 * time.Minute
)

// Challenge is a one-time login captcha.
type Challenge struct {
	CaptchaID string `json:"captchaId"`
	Image     string `json:"image"`
	Enabled   bool   `json:"enabled"`
}

// Service issues and verifies login captchas.
type Service struct {
	cache   cache.Store
	enabled bool
	ttl     time.Duration
}

func NewService(store cache.Store, enabled bool, ttl time.Duration) *Service {
	if ttl <= 0 {
		ttl = defaultTTL
	}
	return &Service{cache: store, enabled: enabled, ttl: ttl}
}

func (s *Service) Enabled() bool {
	return s != nil && s.enabled
}

func Key(id string) string {
	return "admin:captcha:" + id
}

func (s *Service) Issue(ctx context.Context) (*Challenge, error) {
	if !s.Enabled() {
		return &Challenge{Enabled: false}, nil
	}
	code, err := randomCode(codeLength)
	if err != nil {
		return nil, err
	}
	id := utils.NewID()
	if err := s.cache.Set(ctx, Key(id), code, s.ttl); err != nil {
		return nil, err
	}
	return &Challenge{
		CaptchaID: id,
		Image:     svgDataURI(code),
		Enabled:   true,
	}, nil
}

func (s *Service) Verify(ctx context.Context, id, code string) bool {
	if !s.Enabled() {
		return true
	}
	id = strings.TrimSpace(id)
	code = strings.ToUpper(strings.TrimSpace(code))
	if id == "" || code == "" {
		return false
	}
	stored, err := s.cache.Get(ctx, Key(id))
	_ = s.cache.Del(ctx, Key(id))
	if err != nil {
		return false
	}
	return strings.EqualFold(stored, code)
}

func randomCode(n int) (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(codeAlphabet)))
	for i := 0; i < n; i++ {
		idx, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(codeAlphabet[idx.Int64()])
	}
	return b.String(), nil
}

func svgDataURI(code string) string {
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="120" height="40" viewBox="0 0 120 40">
  <rect width="120" height="40" rx="8" fill="#eef3ff"/>
  <path d="M8 28 C28 8, 48 34, 72 16 S104 30, 114 12" stroke="#9bb6ff" fill="none" stroke-width="1.4"/>
  <path d="M6 12 C30 30, 54 6, 80 24 S108 10, 116 26" stroke="#c4b5fd" fill="none" stroke-width="1.2"/>
  <text x="60" y="27" text-anchor="middle" font-size="22" font-family="Verdana, sans-serif" font-weight="700" letter-spacing="4" fill="#334155">%s</text>
</svg>`, code)
	return "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
}
