# CLAUDE.md

Guidance for Claude Code in this repository. The workspace conventions in `~/Laboratory/CODING.md`
apply; this file adds what is particular to harvey.

## State

v0.0.21 is a rewrite that starts from an empty tree. So far it has `help`, `version`, `license`,
`/model`, `/ask`, the settings file and the three ways of running a command. A question is searched
for in the named `cmarkfind` sets and `agents/knowledge.db` (`sources.go`), each of which gives its
ranked sections; they are ranked together by `passage`, chosen within a budget (`passages.go`) and
sent to Ollama with the question (`ask.go`). Each step is
recorded in `agents/sessions/` (`eventlog.go`). `TestQuestionSet` checks a question file against a
workspace without a model.
`SPEC.md` says what it does. `make` builds `bin/harvey` and `make test` runs the tests. The release
scripts are carried over from v0.0.20 and have not been tried on the new layout.

The package is the root directory, and `cmd/harvey` is only `main`. `commands.go` holds the one
command table.

v0.0.20's source is on the `experiment-2026` branch. Read it for lessons; do not copy code across
without deciding that the new design wants it. Nothing needs to be backward compatible.

Plans, designs, decision records and hand-offs are in the workspace, under
`~/Laboratory/agents/projects/harvey/`. Read the accepted plan there before starting work.

## Goal

Make small models under Ollama useful by controlling what each call sees.

- Each model call starts fresh, with a fixed budget. State lives outside the model.
- Code does what can be done deterministically: searching, selecting, cutting, checking.
- Every tool result is capped before a model sees it.
- Plain text first: Markdown and Fountain.

The first job is answering from the author's writing and knowledge base. Prose editing and code
editing come later.

## Design rules

- **One command language** for shell, REPL and scripts, each command defined once. In the REPL and in
  scripts a command is `/` and a name; any other line is a question. A script reads like the REPL.
- A mistyped command is a usage error and never reaches the model.
- The command registry and the terminal interface come from `github.com/rsdoiel/repl`.
- Options, verbs and exit codes follow `CODING.md`: `help`, `version` and `license` work as verbs and
  as options, and every failure has a class.
- The session log is event-oriented JSON Lines and is the record; Markdown is rendered from it.

## How to work

- Test first: see the test fail, then implement.
- `SPEC.md` grows with the code: each requirement arrives with the test that proves it.
- Keep files short and functions small, so that one function and its test make a piece of work a
  small model can be given.
- Every exported symbol has a `/** ... */` comment with `Parameters:`, `Returns:` and `Example:`.
- Commit or push only when asked. Ask before adding an option or a command.
- `version.go`, `CITATION.cff` and `about.md` are generated from `codemeta.json`; do not edit them by
  hand. `README.md` is written by hand: do not regenerate it.

## Related modules

| Module | For |
|---|---|
| `github.com/rsdoiel/repl` | command registry, terminal interface |
| `github.com/rsdoiel/knowledge` | decisions and observations (`kb`) |
| `github.com/rsdoiel/cmarkfind` | search over Markdown |
| `github.com/rsdoiel/markdownweb` | retrieving Markdown web content |
| `github.com/rsdoiel/passage` | keywords and ranking |

Until `passage` v0.0.1 is public, an uncommitted `go.work` takes `../passage`, and `../cmarkfind` and
`../knowledge` from their `passage` branches, which have the `Sections` calls.
