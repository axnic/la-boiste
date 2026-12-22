package config

import "strings"

// InAgentHome tells if a mount path is a directory of the agent user.
func InAgentHome(path string) bool { return strings.HasPrefix(path, "/home/agent/") }
