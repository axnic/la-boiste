package lb

import (
    "la-boiste.dev/boiste/mise/agentic"
    "la-boiste.dev/boiste/mise"
)

name: "first-sandbox"

volumes: {
    work:   {kind: "dir"} // your projects
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

// Claude Code in the managed image, with its hosts open. Its sign-in stays in
// the volume "claude". The library "mise" writes the image, and the build
// reaches only the hosts that the image needs.
sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
    mounts: "/home/agent/work": volumes.work

    // The name and email are for the commits in the sandbox.
    #mise: git: {name: "Ana Souza", email: "ana@example.com"}

    // Node.js 22, copied from the paragraph after the file in the tutorial.
    #mise: tools: node: "22"
    #mise: packages: {libatomic: true}

    // Claude is open already. Add npm for "npm install".
    allowOutbound: "registry.npmjs.org:443": true
}
