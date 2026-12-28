package onboarding

var sizeStep = step{
	key: "size", ask: "How large is the sandbox?",
	options: []string{"small: 2 CPUs and 2G of memory, enough for most projects", "large: 4 CPUs and 8G, for a compiler or a large build"},
	set: func(o *setup, v string) error {
		o.Large = v == "large"

		return oneOf(v, "small", "large")
	},
}
