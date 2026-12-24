package lb

import (
    "la-boiste.dev/boiste/mise/agentic"
    "la-boiste.dev/boiste/mise"
)

name: "my-api"

volumes: {
    work:   {kind: "dir"} // the clone of your API, made inside the sandbox
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

// Claude Code in the managed image. Node.js 24 and npm come with the image.
// The Mac folder of the API is NOT mounted: code goes in and out with Git.
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
    mounts: "/home/agent/work": volumes.work

    // Name and email of the commits made by the agent. Replace them.
    #mise: git: {name: "Your Name", email: "you@example.com"}

    // Only the npm registry is opened besides Claude. Nothing else.
    allowOutbound: "registry.npmjs.org:443": true

    // If your API needs Node.js 22 instead, uncomment these two lines:
    // #mise: tools: node: "22"
    // #mise: packages: {libatomic: true}
}
