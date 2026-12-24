Commands decided from README + getting-started.md, before any replay
1. curl -fsSL https://install.microsandbox.dev | sh -s -- --version 0.8.5 ; PATH lines ; release download block ; msb/la-boiste/git --version
2. la-boiste start  (in ~/first-sandbox), answer y
3. la-boiste ssh ; curl https://example.org/ ; claude ; URL ; code ; /exit ; exit
4. cd ~/my-site ; git init -b main ; printf .gitignore ; git add . && git commit
5. la-boiste ssh first-sandbox -- git init --bare /home/agent/work/site.git ; GIT_SSH_COMMAND=... git push ssh://first-sandbox/home/agent/work/site.git main
6. la-boiste ssh first-sandbox ; git clone -b main ~/work/site.git ~/work/site ; npm install ; claude
7. la-boiste ssh first-sandbox -L 5173:localhost:5173 ; npm run dev ; open http://localhost:5173
8. git push origin agent-work ; (Mac) git fetch ... agent-work:agent-work ; compare ; merge
9. exit ; la-boiste stop first-sandbox
