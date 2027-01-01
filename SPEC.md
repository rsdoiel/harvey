---
title: "harvey: specification"
---

# harvey: specification

This page says what `harvey` does now and what a change to it must keep. It does
not describe planned work. Each requirement names its proof: a test in this
repository, or a person who checks it by reading.

## Terms

- **Command** (`repl.Verb`): a named operation in harvey's one command table.
- **Shell** (`Run`): `harvey VERB [ARGUMENTS...]`.
- **Screen** (`screen`): the full screen interface.
- **Script** (`repl.Registry.Script`): lines read from standard input and run as if typed.
- **Command line**: on the screen and in a script, a line that starts with one `/`.
- **Settings file** (`loadConfig`): `agents/harvey.yaml` in the current directory.

## Requirements

### Commands

- R-001: A command MUST give the same output and exit code from the shell, the screen and a script.
  Proof: test `TestThreeWays`
- R-002: `help`, `version` and `license` MUST work as commands and as the options `-h`/`--help`, `-v`/`--version` and `-l`/`--license`, each option doing what its command does.
  Proof: test `TestOptionsAreVerbs`
- R-003: An unknown command, an unknown option or a wrong argument MUST exit 2, with a one line error and no result.
  Proof: test `TestThreeWays`
  Proof: test `TestBadCommandLine`
- R-004: A line that is not a command, including one that starts with `//`, MUST exit 1 saying that answering is not built. A blank line MUST do nothing.
  Proof: test `TestPlainLineIsNotAnsweredYet`
- R-005: A result that cannot be written MUST exit 74.
  Proof: test `TestWriteFailureIsIO`

### Without the screen

- R-006: When input or output is not a terminal, harvey with no command MUST run its input as a script and MUST write no screen escapes.
  Proof: test `TestPipedRunsWithoutTheScreen`
- R-007: A script MUST stop at the first line that fails, and the error MUST name the line.
  Proof: test `TestScriptStopsAtTheFirstFailure`

### Settings

- R-008: A missing settings file, or one that sets nothing, MUST be accepted.
  Proof: test `TestConfigAccepted`
- R-009: A settings file that has any setting, or is not valid YAML, MUST exit 78 before any line is run. `help`, `version` and `license` from the shell MUST still work.
  Proof: test `TestConfigWrong`
- R-010: A settings file that may not be read MUST exit 77, and one that cannot be read for another reason MUST exit 74.
  Proof: test `TestConfigNotReadable`
