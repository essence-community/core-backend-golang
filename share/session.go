// Package share содержит систему управления сессиями пользователей
package share

import (
	"net/http"
	"share/utils"
	"time"

	"github.com/google/uuid"
)

// SessionCheckType определяет способ проверки сессии
type SessionCheckType int

// Константы для типов проверки сессии
const (
	ParamType          SessionCheckType = iota // Проверка только по параметру запроса
	CookieType         SessionCheckType = iota // Проверка только по cookie
	ParamAndCookieType SessionCheckType = iota // Проверка по параметру И cookie (оба должны быть)
	ParamOrCookieType  SessionCheckType = iota // Проверка по параметру ИЛИ cookie (достаточно одного)
)

// Session представляет сессию пользователя
// Содержит информацию о пользователе, его правах и данных сессии
type Session struct {
	Id           string           `json:"id"`            // Уникальный идентификатор пользователя
	Login        string           `json:"login"`         // Логин пользователя
	SessionId    uuid.UUID        `json:"session_id"`    // Уникальный идентификатор сессии
	Provider     string           `json:"provider"`      // Провайдер аутентификации
	PrivateData  map[string]any   `json:"private_data"`  // Приватные данные сессии (не передаются клиенту)
	Data         map[string]any   `json:"data"`          // Публичные данные сессии (передаются клиенту)
	Action       []string         `json:"action"`        // Список разрешенных действий пользователя
	IsNew        bool             `json:"-"`             // Флаг новой сессии (не сериализуется в JSON)
	Expire       time.Time        `json:"-"`             // Время истечения сессии (не сериализуется в JSON)
	SessionCheck SessionCheckType `json:"session_check"` // Способ проверки сессии
	Duration     time.Duration    `json:"Duration"`      // Продолжительность сессии
}

// NewSession создает новую сессию с уникальным идентификатором
//
// Возвращает:
//   - Session: Новая сессия с инициализированными полями
//
// Особенности:
//   - Генерирует UUID v7 (если доступен) или v4 для session_id
//   - Устанавливает тип проверки по умолчанию (ParamOrCookieType)
//   - Продолжительность сессии по умолчанию - 1 час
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

// Answer создает ответ с данными сессии для клиента
//
// Параметры:
//   - min: Если true, возвращает только минимальные данные (session_id и provider)
//   - key: Секретный ключ для подписи session_id
//
// Возвращает:
//   - map[string]any: Данные сессии для отправки клиенту
//
// Особенности:
//   - Подписывает session_id с помощью секретного ключа
//   - При min=false включает все публичные данные сессии
//   - Всегда включает подписанный session_id и тип провайдера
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

// CreateCookie создает HTTP cookie для сессии
//
// Параметры:
//   - cookie: Базовый cookie с настройками (имя, домен, путь и т.д.)
//   - secret: Секретный ключ для подписи session_id
//
// Возвращает:
//   - *http.Cookie: HTTP cookie с подписанным session_id
//
// Особенности:
//   - Копирует все настройки из базового cookie
//   - Устанавливает значение как подписанный session_id
//   - Устанавливает время истечения из сессии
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
