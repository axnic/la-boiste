package lb

import (
    "la-boiste.dev/boiste/mise/agentic"
    "la-boiste.dev/boiste/mise"
)

name: "bind-test"

volumes: {
    claude: {kind: "dir"}
}

sandbox: mise.#Sandbox & (agentic.claude & {#state: volumes.claude}).#use & {
    mounts: "/home/agent/my-api": {kind: "file", path: "./my-api", mode: "rw"}
    #mise: git: {name: "Your Name", email: "you@example.com"}
    allowOutbound: "registry.npmjs.org:443": true
}
