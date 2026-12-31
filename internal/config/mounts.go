package config

import (
	"fmt"
	"strings"
)

// User is the user of the sandbox that the Boistefile declares: the agent works
// as this user. The image must have it.
type User struct {
	Name string `json:"name"`
	Home string `json:"home"`
	UID  uint32 `json:"uid"`
	GID  uint32 `json:"gid"`
}

// defaultUser is the user of the managed image.
var defaultUser = User{Name: "agent", Home: "/home/agent", UID: 1000, GID: 1000}

// Account is the user that owns the files, the volumes and the processes of the
// agent: the declared one, or the one of the managed image.
func (s *Sandbox) Account() User {
	if s.User != nil {
		return *s.User
	}

	return defaultUser
}

// Login is the user of the SSH sessions. With no declared user, an existing
// image can have no "agent": the sessions are then root.
func (s *Sandbox) Login() string {
	if s.User == nil && s.Image.Ref != "" {
		return "root"
	}

	return s.Account().Name
}

// InHome tells if a path is under the home of the user.
func (u User) InHome(path string) bool { return strings.HasPrefix(path, u.Home+"/") }

// Owner is the argument of chown. The group of a declared user can have another
// name than the user, so its numbers are used.
func (u User) Owner() string {
	if u == defaultUser {
		return "agent:agent"
	}

	return fmt.Sprintf("%d:%d", u.UID, u.GID)
}
