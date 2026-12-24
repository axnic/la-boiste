package lb

import (
    "list"
    "la-boiste.dev/boiste"
)

name: "first-sandbox"

volumes: {
    work:   {kind: "dir"} // your projects
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
    // Claude Code in the image. Its sign-in stays in the volume "claude".
    (boiste.claude.#use & {#state: volumes.claude}).out
    mounts: "/home/agent/work": volumes.work

    // The name and email of the commits in the sandbox.
    image: from: mise: git: {name: "Thomas Martin", email: "thomas@example.com"}

    // The sandbox reaches only these hosts: Claude, and npm for "npm install".
    allowOutbound: list.Concat([boiste.claude.outbounds, boiste.mise.npm])

    // The build of the image reaches only these hosts.
    image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
