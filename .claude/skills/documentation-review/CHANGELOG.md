# Changelog

The version of the skill is `metadata.version` in the header of `SKILL.md`. `prepare.sh` writes it in the `meta.json` of each round. Major: a change of the data layout or of an output format. Minor: a new step or option. Patch: a fix of a prompt.

## 2.0.0 (2026-12-24)

- The folder of a run, `<DATA>/<RUN>/`, holds the whole review, and git tracks it. `decisions.md` and `rounds.md` move into it. A new run starts with a copy of the decisions of the newest earlier run. Each round keeps the agent logs (`logs/`) and the files that the agents wrote (`workspace/`).
- `meta.json` replaces `meta.md`. It adds the version and the commit of the skill, the personas, the assistant choice, the models and the runner.
- `scripts/run-round.sh` starts the persona and assistant agents as separate `claude -p` processes from the workspace. In rounds 1 and 2 of run 202612231728, the project instructions, the memory and notes of the session reached the subagents; from a separate process, they did not (rounds 3 and 4).
- `scripts/archive.sh` copies the files of the agents into the round. `scripts/mask.pl` masks the private values for it and for `capture.sh`.
- Run 202612231728 moved to this layout: its `meta.md` files became `meta.json` files (`converted_from`).

## 1.0.0 (2026-12-23, commit 882d1f5)

First version: six personas in four groups, clean copy of the repository, Haiku assistant test, grader, consolidator with a stop rule, replays.
