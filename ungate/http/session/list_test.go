package session

import (
	"testing"
	"time"

	"share"
)

func TestInMemoryListUsersAndSessions(t *testing.T) {
	store := NewInMemoryStore().(*InMemoryStore)
	store.SaveUser("u1", "auth", "admin", map[string]any{"cv_name": "Admin"})
	sess := share.NewSession()
	sess.Id = "u1"
	sess.Login = "admin"
	sess.Provider = "auth"
	sess.Duration = time.Hour
	sess.Expire = time.Now().Add(time.Hour)
	store.SaveSession(&sess)

	users := store.ListUsers()
	if len(users) != 1 || users[0]["ck_id"] != "u1" || users[0]["cv_login"] != "admin" {
		t.Fatalf("users %#v", users)
	}
	sessions := store.ListSessions()
	if len(sessions) != 1 || sessions[0]["id"] != "u1" || sessions[0]["login"] != "admin" {
		t.Fatalf("sessions %#v", sessions)
	}
}
