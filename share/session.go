package share

import (
	"net/http"
	"share/utils"
	"time"

	"github.com/google/uuid"
)

type SessionCheckType int

const (
	ParamType SessionCheckType = iota
	CookieType
	ParamAndCookieType
	ParamOrCookieType
)

type Session struct {
	Id           string           `json:"id"`
	Login        string           `json:"login"`
	SessionId    uuid.UUID        `json:"session_id"`
	Provider     string           `json:"provider"`
	PrivateData  map[string]any   `json:"private_data"`
	Data         map[string]any   `json:"data"`
	Action       []string         `json:"action"`
	IsNew        bool             `json:"-"`
	Expire       time.Time        `json:"-"`
	SessionCheck SessionCheckType `json:"session_check"`
	Duration     time.Duration    `json:"Duration"`
}

func NewSession() Session {
	sessionId := uuid.New()
	if s, err := uuid.NewV7(); err == nil {
		sessionId = s
	}

	return Session{
		Id:           "999999",
		Login:        "",
		SessionId:    sessionId,
		Provider:     "",
		PrivateData:  make(map[string]any),
		Data:         make(map[string]any),
		Action:       make([]string, 0),
		IsNew:        true,
		SessionCheck: ParamOrCookieType,
		Duration:     time.Hour,
	}
}

func (s *Session) Answer(min bool, key []byte) map[string]any {
	res := make(map[string]any)
	if !min {
		for key, value := range s.Data {
			res[key] = value
		}
	}
	res["session"] = s.SessionId.String() + "." + utils.CreateSign(s.SessionId, key)
	res["type_auth_provider"] = s.Provider
	return res
}

func (s *Session) CreateCookie(cookie *http.Cookie, secret []byte) *http.Cookie {
	res := http.Cookie{
		Name:        cookie.Name,
		Secure:      cookie.Secure,
		HttpOnly:    cookie.HttpOnly,
		Quoted:      cookie.Quoted,
		Partitioned: cookie.Partitioned,
		Path:        cookie.Path,
		Domain:      cookie.Domain,
		SameSite:    cookie.SameSite,
		MaxAge:      cookie.MaxAge,
		Value:       s.SessionId.String() + "." + utils.CreateSign(s.SessionId, secret),
		Expires:     s.Expire,
	}

	return &res
}
