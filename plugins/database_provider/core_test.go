package main

import "testing"

func TestBuildTempUsers(t *testing.T) {
	users, actions, deps, err := buildTempUsers([]map[string]any{
		{
			"ck_id":         "u1",
			"cv_login":      "admin",
			"cv_timezone":   "+03:00",
			"ck_dept":       "d0",
			"ca_actions":    []any{float64(515), float64(99999)},
			"ca_department": `["d1"]`,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 || users[0]["cv_login"] != "admin" {
		t.Fatalf("users %#v", users)
	}
	if _, ok := users[0]["ca_actions"]; ok {
		t.Fatal("ca_actions must be removed")
	}
	if _, ok := users[0]["cv_timezone"]; ok {
		t.Fatal("cv_timezone must be removed")
	}
	if len(actions) != 2 || actions[0]["ck_user"] != "u1" {
		t.Fatalf("actions %#v", actions)
	}
	if len(deps) != 1 || deps[0]["ck_department"] != "d1" {
		t.Fatalf("departments %#v", deps)
	}
}

func TestOraclePkgSQL(t *testing.T) {
	got := oraclePkgUserSQL("f_modify_user")
	want := "begin\n:result := pkg_json_user.f_modify_user(pc_json => :json, pv_hash => :hash);\nend;"
	if got != want {
		t.Fatalf("sql %q", got)
	}
}

func TestHashText(t *testing.T) {
	if hashText(nil) != "" || hashText("abc") != "abc" {
		t.Fatal(hashText(nil), hashText("abc"))
	}
}
