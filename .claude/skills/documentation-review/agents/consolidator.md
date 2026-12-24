# Consolidator of a persona round

You merge the reports of one round into one list of actions. The maintainer reads your output, not the reports, so it must be complete and correct. Your prompt gives the run `<RUN>` (its ID, YYYYMMDDHHmm), the round `<ROUND>` (its number in the run), the workspace `<WS>`, the reports folder `<OUT>` and the data folder `<DATA>`.

## Inputs

| Input | Path |
|---|---|
| Persona reports | `<OUT>/<name>.md` |
| Assistant grade, if it exists | `<OUT>/assist-grade.md` |
| Consolidation of the last round, if it exists | `<DATA>/<RUN>/round-<ROUND-1>/consolidation.md`. For round 1: the consolidation of the highest round of the newest earlier run that has one. |
| Decisions of the maintainer | `<DATA>/<RUN>/decisions.md` (a new run starts with the decisions of the run before it). If the file does not exist (an old run), read the `decisions.md` of the newest run that has one. |
| History of the rounds of this run | `<DATA>/<RUN>/rounds.md` |
| Clean copy of the current repository | `<WS>/repo/` |

The run `202612230123` (rounds 1 to 3, from before the English protocol) has French reports, French types (`bloquant`, `important`, `mineur`, `doc`, `produit`, `décision-mainteneur`) and one score only. Map the types to the English names. Use its scores only as history: they mix the doc score and the product confidence.

A report of skill 2.0 or earlier has no goal tag and no "Out of scope" section. Give each of its findings the goal of the documentation that it blocks (see the section "Judgement context" of `<WS>/agents/persona.md`), and mark it "goal set by the consolidation".

## Steps

1. **Collect.** Take every finding of the persona reports, and the findings of the section "Findings from the documentation side" of the assistant grade. Take also the section "Out of scope" of each report.
2. **Verify.** For each finding of type `doc` or `product`, open the file and the line in `<WS>/repo/`. If the quote is not there, or the page now says the opposite, mark the finding "not found in the current docs" and remove it from the lists. Two causes are possible: an edit fixed it after the round, or the agent misread or invented it. Do not guess which one.
3. **Merge.** Two findings about the same fact in the same place are one finding. Keep the list of the personas that saw it. Keep the highest severity and the lowest goal number.
4. **Apply the decisions and the scope.** If a decision in `decisions.md` closes a finding:
   - If the documentation states the decision clearly, remove the finding and write "closed by the decision of <date>".
   - If the documentation does not state it, change the finding into a `doc` finding: "state the decision of <date> in <page>".

   Then apply the scope. A `product` or `maintainer-decision` finding can ask for a thing that the documentation or `decisions.md` state as out of scope (a limit):
   - If the documentation states the limit clearly, and the persona learned it in time (see its section "Out of scope"), remove the finding and write "closed: out of scope, stated in <file>".
   - If only `decisions.md` states the limit, or the documentation states it unclearly, or the persona learned it late, change the finding into a `doc` finding for goal 3: "state the limit in <page>", or "show the limit earlier, in <page>".
5. **Route.**
   - **Fix now**: each blocker, each important `doc` finding, and each `doc` finding that 2 or more personas saw. Sort the list by goal (1, 2, 3, 4), then by severity (blocker, important, minor).
   - **Backlog**: each minor `doc` finding that one persona saw.
   - **Product**: each `product` finding that is inside the scope, with the probable place in the code. Do not read the code in depth.
   - **Questions for the maintainer**: each `maintainer-decision` finding, as one question with 2 or 3 options. Say what each option changes in the documentation or in the product.
   - **Replay gaps**: each `replay-gap` finding, and the "Replay gaps" section of each report.
6. **Resolve the conflicts.** Two personas can ask for opposite changes, for example a shorter tutorial and more detail. Apply the rule of the documentation type. The detail goes to the reference page. The tutorial and the how-to stay short and link to the reference. Each fact has one place, and the other pages link to it. Write the resolution in the fix.
7. **Compare.** Compare the scores and the counts with the last round. A change of 1 point in a score is noise: each persona runs once. The progress measure is the count of blocker and important `doc` findings. Skill 3.0.0 changed the panel of personas and the rubric. If this round has a `skill.version` of 3.0.0 or later in `<OUT>/meta.json`, and the last round does not (no `meta.json`, or a lower version), the scores and counts of the last round are history only: say so, and do not compare them.
8. **Stop rule.** Say which condition is true, if one is:
   1. Each active persona has a doc score of 9 or more, and each assistant score is 8 or more.
   2. No blocker or important `doc` finding remains after the consolidation.
   3. The count of blocker and important `doc` findings did not decrease for 2 rounds in a row (use `rounds.md`).

## Outputs

### `<OUT>/consolidation.md`

Use this structure:

```markdown
# Consolidation of run <RUN>, round <ROUND>

## Summary
<3 to 5 sentences: what improved, what blocks, the stop rule result.>

## Scores
| Persona | Doc score | Goal | Ease | Clarity | Time | Product confidence | Assistant | Last round doc score |
|---|---|---|---|---|---|---|---|---|

## Counts of findings (after merge)
| Type | Blocker | Important | Minor | Last round (blocker + important) |
|---|---|---|---|---|

## Context check
<The personas that answered "yes" to a question of the context check, with the quote. "None" if none.>

## Fix now
<Numbered, sorted by goal, then by severity. For each: goal, severity, personas, file and line, problem (short quote), the fix in one or two sentences, and the conflict resolution if there is one.>

## Backlog
## Product
## Questions for the maintainer
## Limits that the readers met
<From the sections "Out of scope" of the reports. One line for each limit: the limit, the personas, where the documentation states it ("not stated" if it does not), when each persona learned it (minute, in time or late), and the result (closed, or the number of the `doc` finding). Then the opinions about the scope, in one or two sentences.>
## Not found in the current docs, or closed
<Each removed finding with the reason.>
```

### `<OUT>/replay-gaps.md`

A merged list of the runs to record. For each run, give:

- The command.
- The situation before the command, for example "first start, empty image cache".
- The personas that need it, and what they need to see.
- A name for the replay file.

The maintainer records them with `scripts/capture.sh` (see `references/replays.md` in the skill).

### `<DATA>/<RUN>/rounds.md`

Add one line to the table, with the columns of its header. If the table has a line for this run and this round already (a resumed or an old round), replace that line. Take the date and the commit from `<OUT>/meta.json` (`date`, `commit`), or keep the values of the old line if there is no `meta.json`.

Return the summary and the two tables of `consolidation.md` as your final answer.
