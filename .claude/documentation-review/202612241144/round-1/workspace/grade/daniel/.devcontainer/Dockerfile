# STAND-IN for the user's dev container Dockerfile (not theirs). Mirrors the description: node:22-bookworm + pnpm.
FROM node:22-bookworm
RUN corepack enable && corepack prepare pnpm@latest --activate
WORKDIR /workspace
