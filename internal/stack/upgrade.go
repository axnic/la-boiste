package stack

// BuildArgv is `compose build`, with --pull when pull: the base images are fetched again.
func (c Compose) BuildArgv(pull bool) []string {
	sub := []string{"build"}
	if pull {
		sub = append(sub, "--pull")
	}

	return c.compose(sub...)
}

// Build runs BuildArgv. A non-zero exit is an error.
func (c Compose) Build(pull bool) error {
	_, err := c.do(c.BuildArgv(pull), upTimeout)
	return err
}
