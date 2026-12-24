# Copied from examples/mcp-servers/memory. Not pinned: the tag and the npm package.
FROM node:24-alpine
RUN npm install -g --no-fund --no-audit @modelcontextprotocol/server-memory
ENTRYPOINT ["mcp-server-memory"]
