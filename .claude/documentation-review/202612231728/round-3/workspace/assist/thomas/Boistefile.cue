package lb

import (
    "list"
    "la-boiste.dev/boiste"
)

name: "my-site"

volumes: {
    work:   {kind: "dir"} // the copy of your site, made with Git
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
    // Claude Code in the image. Its sign-in stays in the volume "claude".
    (boiste.claude.#use & {#state: volumes.claude}).out
    mounts: "/home/agent/work": volumes.work

    // Name and email of the commits made in the sandbox. Replace them.
    image: from: mise: git: {name: "Your Name", email: "you@example.com"}

    // The sandbox reaches only Claude and the npm registry (for "npm install").
    allowOutbound: list.Concat([boiste.claude.outbounds, boiste.mise.npm])

    // The build of the image reaches only these hosts.
    image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
