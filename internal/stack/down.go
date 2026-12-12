package stack

import ()

// StopContainers is the stop of down: compose stop of every service of the project (see downServices). The volumes stay.
func (c Config) StopContainers() error {
	return c.Run(c.Compose.Bin, c.Compose.StopArgv(c.downServices()...)...)
}
