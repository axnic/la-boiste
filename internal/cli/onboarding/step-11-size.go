package onboarding

var sizeStep = onboardStep{
	key: "size", ask: "How large is the sandbox?",
	options: []string{"small: 2 CPUs and 2G of memory, enough for most projects", "large: 4 CPUs and 8G, for a compiler or a large build"},
	set: func(o *onboarding, v string) error {
		var size string

		err := oneOf(&size, v, []string{"small", "large"})
		o.Large = size == "large"

		return err
	},
}
