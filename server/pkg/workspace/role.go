package workspace

import (
	"errors"
	"strings"
)

var ErrInvalidRole = errors.New("invalid role")

type Role string

const (
	RoleOwner      Role = "owner"
	RoleMaintainer Role = "maintainer"
	RoleWriter     Role = "writer"
	RoleReader     Role = "reader"
)

func (r Role) Valid() bool {
	switch r {
	case RoleOwner, RoleMaintainer, RoleWriter, RoleReader:
		return true
	}
	return false
}

// RoleFrom parses a role case-insensitively.
func RoleFrom(r string) (Role, error) {
	role := Role(strings.ToLower(r))
	if !role.Valid() {
		return role, ErrInvalidRole
	}
	return role, nil
}

// Includes reports whether r grants at least the permissions of role.
func (r Role) Includes(role Role) bool {
	return r.Valid() && role.Valid() && r.rank() >= role.rank()
}

func (r Role) rank() int {
	switch r {
	case RoleOwner:
		return 4
	case RoleMaintainer:
		return 3
	case RoleWriter:
		return 2
	case RoleReader:
		return 1
	}
	return 0
}
