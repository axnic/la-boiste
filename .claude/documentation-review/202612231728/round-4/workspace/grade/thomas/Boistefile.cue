package lb

import (
    "list"
    "la-boiste.dev/boiste"
)

name: "mon-site"

volumes: {
    work:   {kind: "dir"} // a copy of the project, made with Git
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

sandbox: {
    // Claude Code in the image. Its sign-in stays in the volume "claude".
    (boiste.claude.#use & {#state: volumes.claude}).out

    // Only the volume "work" is mounted. No folder of the Mac is visible.
    mounts: "/home/agent/work": volumes.work

    // Name and email of the commits made in the sandbox. Replace them.
    image: from: mise: git: {name: "Your Name", email: "you@example.com"}

    // The sandbox reaches only Claude, and the npm registry for "npm install".
    allowOutbound: list.Concat([boiste.claude.outbounds, boiste.mise.npm])

    // The image build reaches only the Wolfi base and npm.
    image: build: allowOutbound: list.Concat([boiste.mise.base, boiste.mise.npm])
}
