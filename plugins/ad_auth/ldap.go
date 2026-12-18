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

func ldapDial(url, bindUser, bindPass string) (*ldap.Conn, error) {
	conn, err := ldap.DialURL(url)
	if err != nil {
		return nil, err
	}
	if err = conn.Bind(bindUser, bindPass); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func ldapAuth(url, bindUser, bindPass, user, pass string) (bool, error) {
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

func ldapFind(url, bindUser, bindPass, base, user string, attrs []string) (*ldapEntry, error) {
	conn, err := ldapDial(url, bindUser, bindPass)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	req := ldap.NewSearchRequest(base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 1, 0, false,
		fmt.Sprintf("(sAMAccountName=%s)", ldap.EscapeFilter(user)), attrs, nil)
	res, err := conn.Search(req)
	if err != nil || len(res.Entries) == 0 {
		return nil, err
	}
	return entryOf(res.Entries[0]), nil
}

func ldapGroup(url, bindUser, bindPass, base, group string, attrs []string) ([]ldapEntry, error) {
	conn, err := ldapDial(url, bindUser, bindPass)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	req := ldap.NewSearchRequest(base, ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		fmt.Sprintf("(memberOf=%s)", ldap.EscapeFilter(group)), attrs, nil)
	res, err := conn.Search(req)
	if err != nil {
		return nil, err
	}
	out := make([]ldapEntry, 0, len(res.Entries))
	for _, e := range res.Entries {
		item := entryOf(e)
		item.Groups = []string{group}
		out = append(out, *item)
	}
	return out, nil
}

func entryOf(e *ldap.Entry) *ldapEntry {
	attrs := map[string]string{}
	for _, a := range e.Attributes {
		attrs[a.Name] = e.GetAttributeValue(a.Name)
	}
	sid := attrs["objectSid"]
	if raw := e.GetRawAttributeValue("objectSid"); len(raw) > 0 && sid == "" {
		sid = fmt.Sprintf("%x", raw)
	}
	return &ldapEntry{SID: sid, Login: attrs["sAMAccountName"], Attrs: attrs}
}
