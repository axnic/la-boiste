package lb

import (
    "la-boiste.dev/boiste/mise/agentic"
    "la-boiste.dev/boiste/mise/lang"
    "la-boiste.dev/boiste/mise"
)

name: "fastify-api"

volumes: {
    work:   {kind: "dir"} // the bare repository and the clone of the project
    claude: {kind: "dir"} // sign-in and history of Claude Code
}

// Claude Code and Node.js 24 in the managed image. No forge is opened: the
// project goes in and out with Git over SSH (no GitHub, no token).
// npm reaches the public registry, which stays open with no #registries.
sandbox: mise.#Sandbox &
    (agentic.claude & {#state: volumes.claude}).#use &
    (lang.node & {#version: "24"}).#use &
{
    // Nothing of the Mac is mounted here: no folder, no file, no SSH key.
    mounts: "/home/agent/work": volumes.work

    #mise: {
        // The name and email of the commits made in the sandbox.
        git: {name: "Your Name", email: "you@example.com"}

        // Node.js 24 needs this apk package at run time (see boiste-library.md).
        packages: libatomic: true
    }
}
