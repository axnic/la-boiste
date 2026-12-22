// Schema of the registry block of a project template.
// The user writes only `registry: {...}`; this file adds the checks and the defaults.
// Definitions (#...) are closed: a misspelled field is an error.
//
// A registry that is not in the block is reached anonymously (pull only).
// A registry in the block is one credential set: the proxy uses it for pull
// and push, and push is allowed only on the repositories that match a glob.

// --- Secret sources ---
// Exactly one source. The host reads the value; the VM never receives it.

// A variable of the host environment. It cannot change while the proxy runs.
#EnvSource: {env!: string}

// A secret of fnox. The proxy reads it again after a 401.
#FnoxSource: {fnox!: {
	config!:  string                        // path of the fnox configuration
	profile!: string & =~"^[^,]+(,[^,]+)*$" // one profile, or "a,b"
	key!:     string                        // name of the secret
}}

#Source: #EnvSource | #FnoxSource

// --- Authentication ---

// GitHub Container Registry. The token comes from `gh auth token`.
#GHCRAuth: {ghcr!: {}}

// Google registries. The token comes from `gcloud auth print-access-token`.
#GCRAuth: {gcr!: {}}

// Any other registry. A literal password is allowed, but it stays in clear text
// in the template: do not commit it.
#PasswordAuth: {username!: string, password!: string | {from!: #Source}}

#Auth: #GHCRAuth | #GCRAuth | #PasswordAuth

// --- Registry ---
#Registry: {
	url!:  string // https://host[:port]; the VM uses this host in image names
	auth!: #Auth

	// Repository globs (relative to the registry) that accept a push. "*"
	// matches any characters, "/" included. Empty: no push.
	push: *[] | [...string]

	// The host tokens go to their own registry only.
	if auth.ghcr != _|_ {url: =~"^https://ghcr\\.io/?$"}
	if auth.gcr != _|_ {url: =~"^https://(([a-z]+\\.)?gcr\\.io|[a-z0-9-]+-docker\\.pkg\\.dev)/?$"}
}

// The key is a free name.
registry?: [string]: #Registry
