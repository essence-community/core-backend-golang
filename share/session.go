package share

import (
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
}

func NewSession() Session {
	sessionId := uuid.Nil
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
	}
}

func (s *Session) Answer(min bool, key []byte) map[string]any {
	res := make(map[string]any)
	res["session"] = s.SessionId.String() + "." + utils.CreateSign(s.SessionId, key)
	if min {
		return res
	}
	for key, value := range s.Data {
		res[key] = value
	}
	return res
}
