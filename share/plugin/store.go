package plugin

import (
	"share"
	"time"

	"github.com/google/uuid"
)

type SessionStore interface {
	LoadSession(sessionId uuid.UUID) (*share.Session, bool)
	CreateSession(id string, provider string, duration time.Duration, login string, action []string, data map[string]any) (*share.Session, bool)
	SaveSession(*share.Session) bool
	DeleteSession(sessionId uuid.UUID) bool
	IsExpire(sessionId uuid.UUID) bool
	IsExpires(sessionIds []uuid.UUID) uuid.UUIDs
	SaveUser(id string, provider string, login string, data map[string]any) bool
	DeleteUser(id string, provider string) bool
	LoadUser(id string, provider string) (map[string]any, bool)
	LoadUsers(provider string) ([]map[string]any, bool)
	SaveCache(id string, data map[string]any) bool
	DeleteCache(id string) bool
	LoadCache(id string) (map[string]any, bool)
}
