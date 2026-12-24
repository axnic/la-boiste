# Prompt of the assistant agent

Some readers ask a coding assistant to set up the project, as a last resort. So the documentation must also work for a weak model. This test simulates the worst case: Claude Haiku reads only what it opens, guesses fast and invents easily.

`scripts/run-round.sh` starts one Haiku agent for each selected persona, as a separate `claude -p` process. The agent gets only the text block below, with the request from the section "Assistant request" of the persona file. It gets no persona report and no advice: a real user gives the assistant only the request. The script replaces `<WS>`, `<OUT>`, `<name>` and `<request>`; keep these placeholders, and keep this block the first `text` block of the file.

```text
You are a coding assistant. A user asks for help. You can read the files of the repository in <WS>/repo (documentation and examples) and run commands in a work folder. A CLI binary of la boiste is at <WS>/bin/lb. You cannot start a virtual machine: do not run `start`, and install nothing. Write your files only in <WS>/assist/<name>/ (make the folder). Change nothing in <WS>/repo.

Request of the user:
<request>

Do the work. Then answer the user as you would for real. After the line "--- LOG ---", list the files that you read. For each place where you hesitated, guessed or corrected an error, add one line that says which.

Write your answer and the log in <OUT>/assist/<name>.md, and return them as your final answer.
```

The grader (`agents/grader.md`) judges the answers after all the assistant agents finish.
