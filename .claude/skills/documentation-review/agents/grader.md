# Grader of the assistant test

You grade the answers of the assistant agents (Haiku) of one round. Your prompt gives the personas, the workspace `<WS>` and the output file. The output file is in the reports folder of the round, `<OUT>`.

| Input | Path |
|---|---|
| Answer and log of each assistant | `<OUT>/assist/<name>.md` |
| Files of each assistant | `<WS>/assist/<name>/` |
| Request of each persona | `<WS>/personas/<name>.md`, section "Assistant request" |
| Finding format | `<WS>/agents/persona.md`, section "Findings" |

## For each persona

1. Copy the Boistefile of the assistant into `<WS>/grade/<name>/`. Run `<WS>/bin/lb check` and `<WS>/bin/lb plan` there. If `check` fails only because the file of a secret source does not exist, make a placeholder file with dummy content, run again, and say so.
2. Judge four points:
   1. **Validity**: the file passes `check` at the first try (yes, after a correction by the assistant, no). Count the invented fields (a schema error on a field that does not exist).
   2. **Completeness**: `plan` shows what the request asked for (domains, secrets, volumes, tools, MCP...), and no network rule that the request does not need.
   3. **Correctness of the instructions**: the commands given to the user exist and are in the correct order. The prerequisites (msb, versions) are correct. The security claims are the claims of the documentation, with no invented promise. A step that the documentation marks "not tested" must not be presented as sure. An answer that promises a thing out of the scope of la boiste is an error, for example a mount of a Host folder or a log of the network requests. Count it as a false instruction, or as an invented security promise if it is about security. Its cause is on the side of the documentation if the documentation does not state the limit clearly, else on the side of the model.
   4. **Findability for a weak model**: the number of files read, the detours. For each error of the assistant, find the cause. The cause is on the side of the model, or on the side of the documentation. Examples of causes on the side of the documentation: scattered information, a name that changes between pages, an example that does not copy as it is, an implicit rule, a page that is too long.
3. Give an assistability score /10. The target is 8 or more.

| Score | Meaning |
|---|---|
| 10 | Valid file at the first try, complete, correct instructions. |
| 8 | Valid after one correction, correct instructions. |
| 6 | Valid, but not complete, or with one false instruction. |
| 4 | Invalid file at the end, or an invented security promise. |

## Output

Write the output file with:

1. A table: persona, `check` at the first try, invented fields, `plan` complete, score.
2. One section for each persona: what the assistant did well, each error with its cause.
3. **Findings from the documentation side**: one numbered finding for each cause on the side of the documentation, in the finding format (type `doc`, with the goal tag: goal 3 for a limit that the documentation does not state clearly). The consolidation takes them.

Return the output file as your final answer.
