/*
 * la-boiste commit convention: the gitsym format, `type[scope]: Subject`.
 *
 * The rules that matter here are copied from @axnic/commitlint-config-gitsym (MIT, same author), so the
 * repository needs no npm package to lint its commits. The format itself: docs/specification.md of axnic/gitsym.
 */

const baseTypes = ["+", "-", "~", "!", "=", "^", ">", "<", "@", "$", "?", "*"];
const breakingTypes = ["+!", "~!", "-!"];

module.exports = {
  rules: {
    "type-enum": [2, "always", [...baseTypes, ...breakingTypes]],
    "type-empty": [2, "never"],
    "scope-case": [2, "always", "lower-case"],
    "subject-empty": [2, "never"],
    "subject-case": [2, "always", "sentence-case"],
    "subject-full-stop": [2, "never", "."],
    "header-max-length": [2, "always", 100],
    "header-trim": [2, "always"],
    "body-max-line-length": [2, "always", 80],
    "footer-leading-blank": [2, "always"],
  },
  parserPreset: {
    parserOpts: {
      headerPattern:
        /^(?<type>\S+?)(?:\[(?<scope>[^\]]+)\])?:\s(?<subject>.+)$/,
      headerCorrespondence: ["type", "scope", "subject"],
    },
  },
};
