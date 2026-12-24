package lb

import (
    "la-boiste.dev/boiste/mise/agentic"
    "la-boiste.dev/boiste/mise/lang"
    "la-boiste.dev/boiste/mise"
)

name: "homelab"

volumes: {
    work:   {kind: "dir"}
    claude: {kind: "dir"}
}

sandbox: mise.#Sandbox &
    (agentic.claude & {#state: volumes.claude}).#use &
    lang.python.uv.#use &
{
    #mise: git: {name: "Kenji Watanabe", email: "kenji@example.com"}
    mounts: "/home/agent/work": volumes.work
    allowOutbound: "192.168.1.20:3000": true
    secrets: GITEA_TOKEN: {
        from: file: "../gitea-token"
        sendTo: {"192.168.1.20": true}
    }
}
