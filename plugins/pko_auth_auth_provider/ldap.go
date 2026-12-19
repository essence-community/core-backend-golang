package main

import (
	"fmt"

	"github.com/go-ldap/ldap/v3"
)

type ldapEntry struct {
	SID    string
	Login  string
	Attrs  map[string]string
	Groups []string
}

func ldapAuth(url, user, pass string) (bool, error) {
	conn, err := ldap.DialURL(url)
	if err != nil {
		return false, err
	}
	defer conn.Close()
	if err = conn.Bind(user, pass); err != nil {
		return false, nil
	}
	return true, nil
}

func ldapFind(url, bindUser, bindPass, base, user string) (*ldapEntry, error) {
	conn, err := ldap.DialURL(url)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err = conn.Bind(bindUser, bindPass); err != nil {
		return nil, err
	}
	req := ldap.NewSearchRequest(base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 1, 0, false,
		fmt.Sprintf("(sAMAccountName=%s)", ldap.EscapeFilter(user)),
		[]string{"objectSid", "sAMAccountName", "userCertificate", "memberOf"}, nil)
	res, err := conn.Search(req)
	if err != nil || len(res.Entries) == 0 {
		return nil, err
	}
	e := res.Entries[0]
	attrs := map[string]string{
		"userCertificate": e.GetAttributeValue("userCertificate"),
	}
	return &ldapEntry{
		SID:    e.GetAttributeValue("objectSid"),
		Login:  e.GetAttributeValue("sAMAccountName"),
		Attrs:  attrs,
		Groups: e.GetAttributeValues("memberOf"),
	}, nil
}
