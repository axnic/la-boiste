---
name: documentation-review
description: Review the la boiste documentation with simulated readers (personas). Each persona agent reads a clean copy of the repository, writes and validates a Boistefile, replays the next steps from real recorded runs, and reports findings. A Haiku agent tests if the docs work for a weak assistant. A consolidator routes the findings into fixes, decisions and runs to record.
argument-hint: "[names|all] [--dry-run] [--no-assist] [resume YYYYMMDDHHmm]"
disable-model-invocation: true
metadata:
  version: 3.0.0
---

# Documentation review

The user starts this skill with `/documentation-review`. It measures if real types of readers can find, understand and trust the documentation of la boiste. Each persona is an agent that plays one reader with a time budget and reading habits. The main output is the list of findings, routed into actions. The scores show the trend only: each persona runs once in each round, so one point is noise.

A run is one start of the skill. It holds one or more rounds: a round runs the personas and consolidates their reports, then the fixes, then the next round of the same run checks them.

## Goals of the documentation

La boiste is a pet project: one person made it during the holidays. It is not of professional quality, and it is not made for a wide distribution. But a person who finds it must not be lost. The documentation has four goals. Their order is their importance:

1. Tell what the project does: what it is for.
2. Tell how to use it. This is the priority.
3. Tell its limits: what it does not do, and what it does not protect.
4. Explain how it works: its components, and how they fit together.

Each persona tests some of these goals, and each finding has a goal tag. A limit that the documentation states clearly and in time is not a finding: the persona writes it in the section "Out of scope" of its report. A limit that is not stated, is unclear, or that the reader finds too late is a `doc` finding for goal 3, never a request for a feature. `agents/persona.md` (section "Judgement context") owns these rules.

In this file, `$S` is `.claude/skills/documentation-review`. Run the scripts from the root of the repository.

The version of the skill is `metadata.version` in the header of this file. Each change of the skill changes it and adds an entry in `CHANGELOG.md`: major for a change of the data layout or of an output format, minor for a new step or option, patch for a fix of a prompt. `prepare.sh` writes the version in the `meta.json` of each round, so each review says which version made it.

## Arguments

| Argument | Effect |
|---|---|
| `ana,ines` or `all` | Select these personas. Do not ask. |
| `--dry-run` | Do steps 1 and 2 with no reports folder, show the agents that the first round would start, and stop. |
| `--no-assist` | Do not run the assistant test. |
| `resume [YYYYMMDDHHmm]` | Continue a run, by default the newest. See "Resume a run". |

## Structure

| Path | Content | Who reads it |
|---|---|---|
| `agents/persona.md` | Brief of a persona agent: workspace, context check, reading model, time model, scores, report format. | Persona agents |
| `agents/assistant.md` | Prompt of the assistant agent (Haiku). | You, to build the prompt |
| `agents/grader.md` | Instructions of the grader of the assistant test. | Grader agent |
| `agents/consolidator.md` | Merge, verification, routing, stop rule, output formats. | Consolidator agent |
| `personas/<name>.md` | One reader. The header (`name`, `group`, `focus`, `pages`) is for the scripts. `prepare.sh` removes it from the copy that the agent reads. | Scripts, persona agents |
| `references/replays.md` | What a replay is, how to record one, privacy. | You, when the user records replays |
| `scripts/personas.sh` | Lists the personas. With `--changed`: the personas whose pages changed since the last round. | You |
| `scripts/prepare.sh` | Makes the clean copy, builds the CLI, copies the prompts and the replays, writes `meta.json`. Starts `decisions.md` and `rounds.md` of a new run. | You |
| `scripts/run-round.sh` | Starts the persona and assistant agents as separate `claude -p` processes, then copies their reports and logs into the round. | You |
| `scripts/archive.sh` | Copies the files that the agents wrote into the round (`workspace/`). | You |
| `scripts/mask.pl` | Masks the private values (temp and home folders, user, host, token formats). | The scripts |
| `CHANGELOG.md` | The versions of the skill. | Everybody |
| `scripts/capture.sh` | Records one real command run as a replay. | The maintainer, in a terminal |
| `.claude/documentation-review/` | The data folder. One `<YYYYMMDDHHmm>/` folder for each run holds the whole review, and git tracks it: `decisions.md`, `rounds.md`, and one `round-<N>/` folder for each round (`meta.json`, reports, `assist/`, `assist-grade.md`, `consolidation.md`, `replay-gaps.md`, `logs/`, `workspace/`). `replays/` is shared by the runs, and git ignores it. | Everybody |

## Workflow of a run

Steps 1 to 7 are one round. Step 7 can start the next round of the same run.

### 1. Select the personas

If the arguments select personas, go to step 2. Otherwise:

1. Run `sh $S/scripts/personas.sh` for the table of the personas, and `sh $S/scripts/personas.sh --changed` for the personas whose pages changed since the last round.
2. Ask the user with `AskUserQuestion`:
   - Question 1 (multiSelect), "Which part of the documentation do you want to test?". Give one option for each `group` of the table, with the names of its personas in the description. Add "(Recommended)" to a group that contains a changed persona. The user can type names in "Other".
   - Question 2, "Run the assistant test (Haiku) for these personas?": "Yes (Recommended)" or "No". The test is cheap and shows if the docs work as the context of a weak model.

### 2. Prepare the round

For the first round, run `sh $S/scripts/prepare.sh`: it starts a new run, with round 1. For the next rounds, run `sh $S/scripts/prepare.sh <RUN>`: it adds the next round to the run. Keep the values that it prints:

- `RUN`: the ID of the run, the date and time of its start (YYYYMMDDHHmm).
- `ROUND`: the number of the round in the run.
- `WS`: the workspace of the agents for this round.
- `OUT`: the reports of this round, `<DATA>/<RUN>/round-<ROUND>/`.
- `DATA`: the data folder.

The script:

- Copies to `$WS/repo/` the files that a reader of the public repository sees: the tracked files and the new files that git does not ignore. It removes the maintainer files (`.claude/`, `personas/`, `IDEES.md`, `PRD.md`). It keeps `docs/experimentations/`, because the verification page links to it as evidence. The isolation comes from the copy, not from an instruction.
- Builds the CLI into `$WS/bin/lb`. If the build fails, stop and tell the user: a round on a broken CLI gives no useful data.
- Copies `agents/`, the personas (with no header) and the replays into `$WS`.
- For a new run: starts `<DATA>/<RUN>/decisions.md` with a copy of the decisions of the newest earlier run (the decisions stay valid), and an empty `<DATA>/<RUN>/rounds.md`.
- Writes `$OUT/meta.json`: run, round, date, commit, a git tree of the whole working tree (for `personas.sh --changed`), uncommitted files, version and commit of the skill, replays, workspace. `run-round.sh` adds the personas, the models and the runner.

**Dry run.** Run `sh $S/scripts/prepare.sh --workspace-only` instead. Then show the user each agent that the round would start (role, model, prompt with the real paths) and the totals:

- One Opus agent for each persona.
- If the assistant test runs: one Haiku agent for each persona, and one Opus grader.
- One Opus consolidator.

Stop there. Nothing goes in the reports folder.

### 3. Start the agents

Run `sh $S/scripts/run-round.sh <WS> <OUT> <names>` in the background (add `--no-assist` before the names if the assistant test does not run). Wait for its notification.

It starts all the agents at once, each one a separate `claude -p` process that starts in `<WS>`: one Opus agent for each persona, and one Haiku agent for each persona with the prompt of `agents/assistant.md` and the request from the section "Assistant request" of the persona file. A separate process gets no project instructions, no memory and no notes of this session; a subagent of this session gets them, and they bias the findability data. The agents write in a private folder outside `<WS>`, so that no agent sees the files of another one.

Do not read the reports while the agents run: they are long, and the consolidator reads them.

### 4. Check the outputs

`run-round.sh` copies each report into the round, or the final answer of the agent when the report file is missing, and the logs into `<OUT>/logs/`. It names each output that is still missing. Check that `<OUT>/<name>.md` and `<OUT>/assist/<name>.md` exist and are not empty. If an agent returned nothing, read its `<OUT>/logs/<name>.err`, tell the user, and continue with the other reports.

### 5. Grade the assistant test

If the assistant test ran, start one agent with `model: "opus"`:

```text
Read <WS>/agents/grader.md and apply it.
Personas: <names>. Workspace: <WS>. Output: <OUT>/assist-grade.md
```

### 6. Consolidate

Start one agent with `model: "opus"`:

```text
Read <WS>/agents/consolidator.md and apply it.
Run: <RUN>. Round: <ROUND>. Workspace: <WS>. Reports: <OUT>. Data: <DATA>
```

Then run `sh $S/scripts/archive.sh <WS> <OUT>`: it copies the files that the agents wrote (`work/`, `assist/`, `grade/`) into `<OUT>/workspace/`. The round folder then holds the whole round.

Then read only `<OUT>/consolidation.md`. Tell the user, in the language of the user:

- The scores against the last round, and the result of the stop rule.
- The counts of findings by type and severity against the last round.
- The fix list, the questions for the maintainer, the number of replay gaps.
- The limits that the readers met, and the limits that they learned late.
- The personas whose context check says "yes": their findability data is not reliable.

### 7. Decide the next step

Ask the user with `AskUserQuestion`: "Apply the doc fixes, then run the next round", "Apply the doc fixes only", or "Stop here".

- **Questions for the maintainer.** Ask them with `AskUserQuestion`. Write each answer in `<DATA>/<RUN>/decisions.md` with the date. The next consolidation applies it, so the personas do not raise the same point again.
- **Doc fixes.** Apply the "Fix now" list. Follow the documentation rules of the project (simplified technical English, Diátaxis, one fact in one place). Use the documentation agent of the project if one exists. Run the lint of the project.
- **Product findings.** Give the list to the user. Change the code only if the user agrees.
- **Commits.** Do not commit. The user commits. The run folder is tracked: the user commits it with the round, so that the evidence stays with the docs that it reviewed.

For "Apply the doc fixes, then run the next round": after the fixes, go back to step 2 with `sh $S/scripts/prepare.sh <RUN>`. Keep the same personas and the same choice for the assistant test: do not do step 1 again. A new start of the skill makes a new run.

## When the loop stops

The consolidator evaluates the stop rule (step 8 of `agents/consolidator.md`). When a condition is true, stop the loop. Give the user the open questions for the maintainer and `<OUT>/replay-gaps.md`: the documentation cannot fix these items. Recorded replays and decisions can.

## Resume a run

When the user asks to continue a run, or when the newest round has reports but no `consolidation.md`:

1. The run is the folder `<DATA>/<RUN>/` that the user names, or else the newest one. Its round is its highest `round-<N>/`. Read its `meta.json`: it gives the personas and the assistant choice (`personas`, `assistant_test`). A round of skill 1.x has no such fields: take them from the reports that exist.
2. If the workspace of `meta.json` does not exist anymore, run `sh $S/scripts/prepare.sh --workspace-only <RUN> <N>`.
3. Find the first missing output, in this order: persona reports, assistant answers, `assist-grade.md`, `consolidation.md`, `workspace/`. Start again from there, and only for what is missing. For a missing report or answer, run `run-round.sh` with the names that miss one: it runs both agents of each name again. If nothing is missing, go to step 7.

The run `202612230123` (rounds 1 to 3, from before this skill) has no `meta.json`. You can consolidate one of its rounds with a new workspace (`prepare.sh --workspace-only 202612230123 <N>`): the consolidator maps its French types. A finding that an edit fixed after the round shows as "not found in the current docs".

## Replays

Stage B of each scenario compares the docs with real runs, recorded on a real Host with `scripts/capture.sh`. Each round lists the missing runs in `<OUT>/replay-gaps.md`. When the user wants to record replays, or asks how stage B works, read `references/replays.md`.

## Add or change a persona

A persona is one file in `personas/`. Copy an existing file and keep its sections: Focus, Profile, Parameters, Reading habits, Scenario (stage A, stage B), Questions to answer in the report, Assistant request.

- The Focus names the goals of the documentation that the persona tests.
- Each persona has a minimum technical background: terminal, shell, virtual machines, containers, git.
- The main goal of the scenario is inside the scope of la boiste. The scenario makes the persona meet at least one real limit of the project, as a natural need. It does not say that this is a limit, or where the documentation states it: the persona must find it, so that the review measures goal 3. Take the limits from the documentation (`README.md`, `docs/security-model.md#known-limits`) and from `decisions.md`. Do not use a platform that will never be supported.

- The header has `name`, `group`, `focus` and `pages`. `pages` is a list of globs, separated by spaces, that `personas.sh --changed` compares with the changed paths.
- Keep 4 groups or fewer: `AskUserQuestion` accepts 4 options at most.
- Do not name the pages to read in the body: the agent must find them as a reader does.

## Limits of the method

- The clean copy removes the maintainer files from the disk, and `run-round.sh` starts the persona and assistant agents outside the session. Each process still loads the global instructions of the user (`~/.claude/CLAUDE.md`), but no project instructions and no memory of the repository. The context check at the top of each report measures this. The grader and the consolidator are subagents of the session: they get its context, but they do not measure findability.
- An agent reads every word that it opens. The brief tells it to use only the parts that its persona reads, but this stays a simulation.
- Without replays, stage B relies on the verification page, and the product confidence stays low.
