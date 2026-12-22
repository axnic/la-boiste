/*
 * la-boiste commit convention: gitsym, symbol-based types and a mandatory
 * bracketed scope.
 *
 * Format:           type[scope]: Subject
 * Breaking change:  type![scope]: Subject   (only +!, ~!, -! are valid)
 *
 * The format: https://github.com/axnic/gitsym. The summary for this
 * repository: CONTRIBUTING.md, "Commit conventions".
 */

/**
 * Allowed commit types.
 */
const types = [
  { value: "+", name: "+    Add       — new feature, command, resource" },
  { value: "-", name: "-    Remove    — delete code, file, dead feature" },
  {
    value: "~",
    name: "~    Improve   — perf, config, behavioral improvement (non-bug)",
  },
  { value: "!", name: "!    Fix       — repair a bug or broken behavior" },
  {
    value: "=",
    name: "=    Refactor  — no behavior change (style, tests, DX, CI)",
  },
  {
    value: "^",
    name: "^    Bump      — dependency version upgrade or downgrade",
  },
  { value: ">", name: ">    Move      — rename or relocate resources" },
  { value: "<", name: "<    Revert    — undo a previous commit" },
  { value: "@", name: "@    Docs      — README, AGENTS/ROADMAP, comments" },
  { value: "$", name: "$    Security  — fix, policy, secret management" },
  { value: "?", name: "?    Experiment — POC, investigation, research" },
  { value: "*", name: "*    Wildcard  — does not fit any other type" },
  // Breaking change variants — only addition, improvement, and removal can break.
  {
    value: "+!",
    name: "+!   Add (breaking)     — addition that breaks backward compatibility",
  },
  {
    value: "~!",
    name: "~!   Improve (breaking) — behavioral change that breaks backward compatibility",
  },
  {
    value: "-!",
    name: "-!   Remove (breaking)  — removal that breaks backward compatibility",
  },
];

/**
 * Allowed commit scopes: one for each area of the code (see
 * docs/code-layout.md), plus the cross-cutting concerns. scope-enum is a
 * warning, so a scope outside this list does not fail the check.
 */
const scopes = [
  { value: "cli", name: "cli          — internal/cli, cmd/la-boiste: commands, flags" },
  { value: "config", name: "config       — Boistefile.cue schema, boiste library, lockfile" },
  { value: "approval", name: "approval     — validation of changes, approved commands" },
  { value: "diagnostic", name: "diagnostic   — check: the checks of a configuration" },
  { value: "plan", name: "plan         — plan: changes and diagram" },
  { value: "render", name: "render       — text, colour, JSON and diagrams" },
  { value: "environment", name: "environment  — use cases of an environment" },
  { value: "image", name: "image        — image builds" },
  { value: "daemon", name: "daemon       — the Daemon process and its services" },
  { value: "runtime", name: "runtime      — sandbox, msb, state, guestproto" },
  { value: "lbguest", name: "lbguest      — the guest program" },
  { value: "sshagent", name: "sshagent     — the filtered SSH agent" },
  { value: "mcp", name: "mcp          — the MCP aggregator" },
  { value: "registry", name: "registry     — the registry proxy" },
  { value: "e2e", name: "e2e          — end-to-end and VM tests, test fakes" },
  { value: "examples", name: "examples     — examples/" },
  { value: "experimentations", name: "experimentations — docs/experimentations" },
  { value: "deps", name: "deps         — Go module or tool version bumps" },
  { value: "ci", name: "ci           — .github, .rtunk, .mise.toml, .goreleaser.yml" },
  { value: "docs", name: "docs         — README, docs/, AGENTS.md, CONTRIBUTING.md" },
];

/** @type {import('cz-git').UserConfig} */
module.exports = {
  rules: {
    "body-full-stop": [0, "always", "."],
    "body-leading-blank": [0, "always"],
    "body-empty": [0, "always"],
    "body-max-length": [2, "always", Infinity],
    "body-max-line-length": [2, "always", 80],
    "body-min-length": [2, "always", 0],
    "body-case": [2, "always", "sentence-case"],
    // Built-in disabled: replaced by the squash-aware local rule below.
    "footer-leading-blank": [0, "always"],
    "squash-footer-leading-blank": [2, "always"],
    "footer-empty": [0, "always"],
    "footer-max-length": [2, "always", Infinity],
    "footer-max-line-length": [2, "always", 80],
    "footer-min-length": [2, "always", 0],
    // header-case disabled: symbol prefixes (+, ~, …) have no case.
    "header-case": [0, "always", "sentence-case"],
    "header-full-stop": [2, "never", "."],
    "header-max-length": [2, "always", 100],
    "header-min-length": [2, "always", 0],
    "header-trim": [2, "always"],
    "references-empty": [0, "never"],
    // scope-enum set to warning: multi-scope commits (scope1,scope2) won't
    // match a single enum entry; actual validation is enforced by the
    // cz-git prompt instead.
    "scope-enum": [1, "always", scopes.map((s) => s.value)],
    "scope-case": [2, "always", "lower-case"],
    "scope-empty": [2, "never"],
    "scope-max-length": [2, "always", Infinity],
    "scope-min-length": [2, "always", 0],
    "subject-case": [2, "always", "sentence-case"],
    "subject-empty": [2, "never"],
    "subject-full-stop": [2, "never", "."],
    "subject-max-length": [2, "always", 100],
    "subject-min-length": [2, "always", 0],
    "subject-exclamation-mark": [0, "never"],
    "type-enum": [2, "always", types.map((t) => t.value)],
    "type-case": [0, "always", "lower-case"],
    "type-empty": [2, "never"],
    "type-max-length": [2, "always", Infinity],
    "type-min-length": [2, "always", 0],
    "signed-off-by": [0, "always", "Signed-off-by: "],
  },
  plugins: [
    {
      rules: {
        // Same check as footer-leading-blank, skipped for GitHub squash-merge
        // commits (subject ending in "(#N)"): their body is the free-form PR
        // description, where a wrapped line such as "word: text" is parsed as
        // a footer trailer. Direct commits stay strictly checked.
        "squash-footer-leading-blank": ({ header, raw, footer }) => {
          if (!footer || /\(#\d+\)$/.test(header)) return [true];
          const lines = raw.split(/\r?\n/);
          const at = lines.indexOf(footer.split(/\r?\n/)[0]);
          return [
            at <= 0 || lines[at - 1] === "",
            "footer must have leading blank line",
          ];
        },
      },
    },
  ],
  parserPreset: {
    parserOpts: {
      headerPattern: /^(\S+?)\[([^\]]+)\]:\s(.+)$/,
      headerCorrespondence: ["type", "scope", "subject"],
      breakingHeaderPattern: /^([+~-]!)\[([^\]]+)\]:\s(.+)$/,
      breakingHeaderCorrespondence: ["type", "scope", "subject"],
    },
  },
  prompt: {
    allowBreakingChanges: ["+!", "~!", "-!"],
    allowCustomScopes: false,
    allowEmptyScopes: false,
    enableMultipleScopes: true,
    scopeEnumSeparator: ",",
    typesSearchValue: false,
    skipQuestions: ["body", "footerPrefix", "footer"],
    upperCaseSubject: true,
    useCommitSignGPG: true,
    useEmoji: false,
  },
};
