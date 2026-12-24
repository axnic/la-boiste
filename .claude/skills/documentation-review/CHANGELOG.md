# Changelog

The version of the skill is `metadata.version` in the header of `SKILL.md`. `prepare.sh` writes it in the `meta.json` of each round. Major: a change of the data layout or of an output format. Minor: a new step or option. Patch: a fix of a prompt.

## 3.0.0 (2026-12-24)

- New panel of 8 personas in 4 groups, with a minimum technical background (terminal, shell, virtual machines, containers, git), women and men from several countries, and some readers of English as a second language. "Discover and start": `ana`, `daniel`. "Limits and security": `ines`, `sofia`. "Daily use": `priya`, `wei`. "Understand": `lukas`, `kenji`. They replace `thomas`, `lea`, `karim`, `yann` and `nadia`; `ines` stays, with changes. The budgets are shorter: a reader gives a pet project less time than a product. Each scenario makes its persona meet at least one real limit of the project, and does not say where the documentation states it.
- `SKILL.md` and `agents/persona.md` state the nature of the project and the four goals of the documentation, in order: what it does, how to use it, its limits, how it works.
- Scope rule (`agents/persona.md`): a limit that the documentation states clearly and in time is not a finding and lowers no score. A limit that is not stated, is unclear, or is found late is a `doc` finding for goal 3. A wish for a feature outside the scope is never a `product` finding. `product` is now a behavior of the CLI, inside the scope, that is wrong, surprising, or that contradicts the documentation.
- Each finding has a goal tag (`[goal: 1|2|3|4]`), and the doc score weighs the defects by goal. The report has a new section 11, "Out of scope"; "What works well" becomes section 12.
- Consolidator: it closes a `product` or `maintainer-decision` finding that asks for a stated limit ("closed: out of scope, stated in <file>"), or changes it into a `doc` finding for goal 3. It sorts "Fix now" by goal, then by severity, and adds the section "Limits that the readers met".
- Grader: an answer that promises a thing out of the scope is an error. Its cause is the documentation if the documentation does not state the limit clearly, else the model.
- Major version: the format of the persona report changed (goal tag, section 11). The scores of 3.0 are not comparable with the scores of earlier versions: the panel and the rubric changed.

## 2.0.0 (2026-12-24)

- The folder of a run, `<DATA>/<RUN>/`, holds the whole review, and git tracks it. `decisions.md` and `rounds.md` move into it. A new run starts with a copy of the decisions of the newest earlier run. Each round keeps the agent logs (`logs/`) and the files that the agents wrote (`workspace/`).
- `meta.json` replaces `meta.md`. It adds the version and the commit of the skill, the personas, the assistant choice, the models and the runner.
- `scripts/run-round.sh` starts the persona and assistant agents as separate `claude -p` processes from the workspace. In rounds 1 and 2 of run 202612231728, the project instructions, the memory and notes of the session reached the subagents; from a separate process, they did not (rounds 3 and 4).
- `scripts/archive.sh` copies the files of the agents into the round. `scripts/mask.pl` masks the private values for it and for `capture.sh`.
- Run 202612231728 moved to this layout: its `meta.md` files became `meta.json` files (`converted_from`).

## 1.0.0 (2026-12-23, commit 882d1f5)

First version: six personas in four groups, clean copy of the repository, Haiku assistant test, grader, consolidator with a stop rule, replays.
