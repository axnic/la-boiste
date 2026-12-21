FROM node:24-alpine
RUN npm install -g --no-fund --no-audit @modelcontextprotocol/server-memory
# No "command" in la-boiste.cue: the server starts with this entrypoint.
ENTRYPOINT ["mcp-server-memory"]
