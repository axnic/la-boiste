# Replays: real runs for stage B

Read this page when the user wants to record replays, or asks how stage B works.

## Why replays exist

A persona agent cannot run `start`: it creates MicroVMs and changes the Host of the maintainer. Without real output, stage B of a scenario (install, start, sign-in, work, incidents) is a guess, and the product confidence stays low for each round.

A replay is the real output of one command, recorded on a real Host, with its duration, its exit code and the versions. The persona decides its command from the documentation first, then reads the replay. It compares what the documentation announced with what really happened: messages, prompts of the operating system, duration, next step. A difference is a `doc` finding. The duration goes to the wait time of the persona, apart from its reading budget.

When no replay matches, the persona writes a replay gap. The consolidation merges the gaps into `<OUT>/replay-gaps.md`. That file is the list of runs for the maintainer to record. With each replay, the simulation gets nearer to a real run.

## Record a replay

Run the command on a real Host, in a terminal, through `capture.sh`. The command stays interactive: approval questions and prompts work as usual.

```sh
REPLAY_NOTE="first start after the install, empty image cache" \
  sh .claude/skills/documentation-review/scripts/capture.sh start-first-run la-boiste start quickstart
```

- The first argument is the name of the replay. Use `<command>-<situation>`, for example `start-first-run`, `status-no-answer`, `ssh-git-push-strict`.
- `REPLAY_NOTE` describes the situation before the command. The persona uses it to know if the replay matches its step.
- The script refuses a name that exists: a replay is a record, so it is never replaced.
- The script writes `.claude/documentation-review/replays/<name>.md` and exits with the code of the command.

## Format

```markdown
# Replay: <name>

| Field | Value |
|---|---|
| Command | `<command>` |
| Situation | <REPLAY_NOTE> |
| Date | <YYYY-MM-DD> |
| Exit code | <code> |
| Duration | <seconds> s |
| la boiste | <la-boiste --version> |
| msb | <msb --version> |
| Host | <system, architecture, memory> |

## Output
<the terminal output, as the terminal showed it>
```

The persona agents find replays with `grep -H '^| Command' <WS>/replays/*.md`. Keep this line format.

## Privacy

The script masks the home folder, the user name, the host name and the usual token formats (GitHub, GitLab, Anthropic, OpenAI, Slack, AWS, and `token=`, `secret=`, `password=`, `api_key=` values). It does not find every secret. Read each replay before you share it or before you copy it outside `.claude/documentation-review/`, which git ignores.

## Replays are data, not fixtures

Do not write a replay by hand, and do not change its output. A persona trusts a replay as a real run. An invented output gives findings about a behavior that does not exist.
