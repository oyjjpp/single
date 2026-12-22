package session

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"admin-system/internal/platform/cache"
)

// Record is the Redis payload for one login session.
type Record struct {
	RefreshToken string `json:"refreshToken"`
	Username     string `json:"username"`
	IP           string `json:"ip"`
	UserAgent    string `json:"userAgent"`
	LoginAt      string `json:"loginAt"`
}

type Item struct {
	SessionID string
	UserID    uint64
	Username  string
	IP        string
	UserAgent string
	LoginAt   string
	ExpiresIn int64
}

type Store struct {
	cache *cache.Client
}

func NewStore(cacheClient *cache.Client) *Store {
	return &Store{cache: cacheClient}
}

func Encode(record Record) (string, error) {
	payload, err := json.Marshal(record)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

// Decode accepts the current JSON payload and the legacy raw refresh-token string.
func Decode(raw string) Record {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "{") {
		var record Record
		if json.Unmarshal([]byte(raw), &record) == nil && record.RefreshToken != "" {
			return record
		}
	}
	return Record{RefreshToken: raw}
}

func (s *Store) Save(ctx context.Context, tenantID, userID uint64, sessionID string, record Record, ttl time.Duration) error {
	payload, err := Encode(record)
	if err != nil {
		return err
	}
	return s.cache.Set(ctx, cache.SessionKey(tenantID, userID, sessionID), payload, ttl)
}

func (s *Store) Get(ctx context.Context, tenantID, userID uint64, sessionID string) (Record, error) {
	raw, err := s.cache.Get(ctx, cache.SessionKey(tenantID, userID, sessionID))
	if err != nil {
		return Record{}, err
	}
	return Decode(raw), nil
}

func (s *Store) Delete(ctx context.Context, tenantID, userID uint64, sessionID string) error {
	return s.cache.Del(ctx, cache.SessionKey(tenantID, userID, sessionID))
}

func (s *Store) RevokeUser(ctx context.Context, tenantID, userID uint64) error {
	return s.cache.DeleteByPrefix(ctx, cache.SessionUserPrefix(tenantID, userID))
}

func (s *Store) RevokeUserExcept(ctx context.Context, tenantID, userID uint64, keepSessionID string) error {
	keys, err := s.cache.ScanKeys(ctx, cache.SessionUserPrefix(tenantID, userID)+"*")
	if err != nil {
		return err
	}
	keep := cache.SessionKey(tenantID, userID, keepSessionID)
	toDelete := make([]string, 0, len(keys))
	for _, key := range keys {
		if key != keep {
			toDelete = append(toDelete, key)
		}
	}
	return s.cache.Del(ctx, toDelete...)
}

func (s *Store) RevokeTenant(ctx context.Context, tenantID uint64) error {
	return s.cache.DeleteByPrefix(ctx, cache.SessionTenantPrefix(tenantID))
}

func (s *Store) ListByTenant(ctx context.Context, tenantID uint64) ([]Item, error) {
	keys, err := s.cache.ScanKeys(ctx, cache.SessionTenantPrefix(tenantID)+"*")
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(keys))
	for _, key := range keys {
		userID, sessionID, ok := parseSessionKey(tenantID, key)
		if !ok {
			continue
		}
		raw, getErr := s.cache.Get(ctx, key)
		if getErr != nil {
			continue
		}
		record := Decode(raw)
		ttl, ttlErr := s.cache.TTL(ctx, key)
		expiresIn := int64(0)
		if ttlErr == nil && ttl > 0 {
			expiresIn = int64(ttl.Seconds())
		}
		items = append(items, Item{
			SessionID: sessionID,
			UserID:    userID,
			Username:  record.Username,
			IP:        record.IP,
			UserAgent: record.UserAgent,
			LoginAt:   record.LoginAt,
			ExpiresIn: expiresIn,
		})
	}
	return items, nil
}

func parseSessionKey(tenantID uint64, key string) (uint64, string, bool) {
	prefix := cache.SessionTenantPrefix(tenantID)
	if !strings.HasPrefix(key, prefix) {
		return 0, "", false
	}
	rest := strings.TrimPrefix(key, prefix)
	userPart, sessionID, ok := strings.Cut(rest, ":")
	if !ok || sessionID == "" {
		return 0, "", false
	}
	userID, err := strconv.ParseUint(userPart, 10, 64)
	if err != nil {
		return 0, "", false
	}
	return userID, sessionID, true
}

func FormatLoginAt(t time.Time) string {
	return t.Format(time.DateTime)
}
