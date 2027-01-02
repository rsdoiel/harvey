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
- **Server** (`ollamaURL`): Ollama on this machine, at `http://127.0.0.1:11434`.
- **Question**: a line that is not a command line and is not blank, or the words given to `/ask`.
- **Material**: the index sets named by the `sets` setting, and the knowledge base (`kbPath`), `agents/knowledge.db` in the current directory.
- **Passage** (`passage`): a section of a page or record, or an observation, as `cmarkfind` or `knowledge` gives it.
- **Chosen model**: the one named by `/model`, else the `model` setting.
- **Session log** (`sessionLog`): the record of one run, one JSON object to a line, in
  `agents/sessions/` under the current directory.

## Requirements

### Commands

- R-001: A command MUST give the same output and exit code from the shell, the screen and a script.
  Proof: test `TestThreeWays`
- R-002: `help`, `version` and `license` MUST work as commands and as the options `-h`/`--help`, `-v`/`--version` and `-l`/`--license`, each option doing what its command does.
  Proof: test `TestOptionsAreVerbs`
- R-003: An unknown command, an unknown option or a wrong argument MUST exit 2, with a one line error and no result.
  Proof: test `TestThreeWays`
  Proof: test `TestBadCommandLine`
- R-004: A blank line MUST do nothing.
  Proof: test `TestBlankLine`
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
- R-009: A settings file with any key but `model`, `context_tokens` and `sets`, a value of the wrong kind, a `context_tokens` below 1, or text that is not one YAML document MUST exit 78 before any line is run. `help`, `version` and `license` from the shell MUST still work.
  Proof: test `TestConfigWrong`
  Proof: test `TestShellModelReadsTheSettings`
- R-010: A settings file that may not be read MUST exit 77, and one that cannot be read for another reason MUST exit 74.
  Proof: test `TestConfigNotReadable`

### Questions

- R-011: A question, including a line that starts with `//` less one `/`, MUST be sent to the chosen model, by itself when there is no material, and its answer written to the output.
  Proof: test `TestQuestionIsAnswered`
- R-012: Every request MUST set the context window, to `context_tokens` or else 8192, and MUST tell the server to refuse a prompt that does not fit rather than cut it.
  Proof: test `TestQuestionIsAnswered`
  Proof: test `TestContextTokensSetting`
- R-013: An answer MUST be followed by a line with the model, the prompt and answer tokens, the window and the times, and then by a line offering a mark. It MUST say when the answer was cut off.
  Proof: test `TestQuestionIsAnswered`
  Proof: test `TestAnswerCutOffIsSaid`
- R-014: Control characters in an answer, other than new line and tab, MUST NOT be written.
  Proof: test `TestAnswerHasNoControlCharacters`
- R-015: A question with no chosen model MUST exit 78 without calling the server.
  Proof: test `TestNoModelChosen`

### Passages

- R-029: `/ask` MUST treat all that follows it as a question, as typed, quotes and apostrophes included, and with nothing MUST exit 2.
  Proof: test `TestQuestionWithPassages`
  Proof: test `TestAskNeedsAQuestion`
  Proof: test `TestAskSendsTheWordsAsTyped`
- R-030: With material, harvey MUST search it for any of the question's words, leaving out common words.
  Proof: test `TestQueryWords`
  Proof: test `TestQuestionWithPassages`
- R-036: A run of Chinese or Japanese in a question MUST be searched for as overlapping pairs of characters.
  Proof: test `TestChineseQuestionFindsAPassage`
- R-031: The passages MUST be the sections that `cmarkfind` gives for each set and `knowledge` for the knowledge base, ranked again among themselves. A passage MUST be named by the reference its library gives, followed by its day when it has one, both in the prompt and after the answer.
  Proof: test `TestPassagesHaveTheirReferenceAndDate`
  Proof: test `TestQuestionWithPassages`
- R-032: Passages MUST be chosen best first within a budget of 1500 tokens, or half the window when that is less, with at most two from one document and each at most 1000 tokens. A passage with none of the words in its own text MUST NOT be chosen.
  Proof: test `TestSelectionKeepsToTheBudget`
- R-033: A question with material MUST be sent with the numbered passages, or word that there are none, and with instructions to cite them and to say when they do not answer.
  Proof: test `TestQuestionWithPassages`
  Proof: test `TestNothingFoundIsSaidToTheModel`
- R-034: An answer to such a question MUST be followed by the reference of each numbered passage, or word that none was found.
  Proof: test `TestQuestionWithPassages`
  Proof: test `TestNothingFoundIsSaidToTheModel`
- R-035: An index set that cannot be read MUST exit 66, and nothing MUST be sent.
  Proof: test `TestUnknownSetIsNoInput`
- R-037: A page's file that is there and cannot be read MUST exit 74, and nothing MUST be sent.
  Proof: test `TestUnreadablePageIsIO`

### Models

- R-016: `/model` MUST list the installed models by name, with the chosen one marked.
  Proof: test `TestModelCommand`
- R-017: `/model NAME` MUST choose an installed model until harvey ends. A name without a tag means `latest`.
  Proof: test `TestModelCommand`
  Proof: test `TestModelChoiceLasts`

### Marking and reading

- R-038: `/mark 1`, `2` or `3` MUST log a `verdict` of good, partly or wrong, with any words after it as the note, for the last answer of the run, or else the last answer in the log written last. An answer not marked has no `verdict`.
  Proof: test `TestMarkMarksTheLastAnswer`
  Proof: test `TestMarkFromTheShellMarksTheLogWrittenLast`
- R-039: `/mark` with no mark or another one MUST exit 2, with no answer to mark MUST exit 66, and on a log whose last line is unfinished MUST exit 65 and leave it as it is.
  Proof: test `TestMarkNeedsAMarkAndAnAnswer`
  Proof: test `TestMarkLeavesAnUnfinishedLogAlone`
- R-040: Each answer, whole or failed, MUST be written as a Markdown file beside its log, which only its owner may read, with the question, what was sent to the model and what came back. Marking it MUST write the file again with the mark and note.
  Proof: test `TestEachQuestionIsRendered`
  Proof: test `TestRenderedWithWhatWasSent`
  Proof: test `TestFailedAnswerIsRendered`
- R-041: `/export` MUST write every marked question, or with sessions named every question in them, as Markdown with no mark or note. With none named, a log of another version MUST be passed over.
  Proof: test `TestExportHidesTheMarks`
  Proof: test `TestExportPassesOverAnOlderLog`
- R-042: `/export` with nothing to write, or a session that has no log, MUST exit 66, and a session name that is a path MUST exit 2.
  Proof: test `TestExportNeedsSomethingToExport`

### Failures

- R-018: A server that cannot be reached, or that fails, MUST exit 69.
  Proof: test `TestServerNotReachable`
  Proof: test `TestServerFailures`
- R-019: A model that is not installed MUST exit 66.
  Proof: test `TestModelCommand`
  Proof: test `TestServerFailures`
- R-020: A prompt refused as too long, or a reply that is not what was expected, MUST exit 65. A reply that ends before the answer is complete, or an answer that cannot be written, MUST exit 74.
  Proof: test `TestServerFailures`
  Proof: test `TestAnswerWriteFailureIsIO`
- R-021: A cancelled question, from the screen or by Ctrl+C in a script, MUST exit 75.
  Proof: test `TestCancelledQuestion`
  Proof: test `TestCtrlCEndsAQuestion`

### Session log

- R-022: A run that asks a question MUST have its own log, which only its owner may read. A run that asks none MUST NOT make one.
  Proof: test `TestEachRunHasItsOwnPrivateLog`
  Proof: test `TestNoLogWithoutAQuestion`
- R-023: Each question MUST be logged as `question`, `prompt` and `answer` events with one question id. The `question` and `prompt` events MUST be written before the request is sent.
  Proof: test `TestPromptIsRebuiltFromTheLog`
  Proof: test `TestPromptIsLoggedBeforeItIsSent`
- R-024: The request body that was sent MUST be rebuilt from the log byte for byte.
  Proof: test `TestPromptIsRebuiltFromTheLog`
- R-025: The `answer` event MUST hold what the model said, as it said it, with the server's counts. An answer that failed MUST be logged with what had arrived, the exit code and the error.
  Proof: test `TestQuestionAndAnswerAreLogged`
  Proof: test `TestFailedAnswerIsLogged`
- R-026: A log that cannot be written MUST exit 74, or 77 when permission is refused. When the `question` or `prompt` event cannot be written, nothing MUST be sent. Nothing MUST be added to a log after a write to it has failed.
  Proof: test `TestLogThatCannotBeWritten`
  Proof: test `TestLogLostDuringAnAnswer`
  Proof: test `TestFailedWriteStartsANewLog`
- R-027: The events `search`, `candidate`, `selection` and `verdict` MUST be read back as written, a candidate with the whole of its passage. A question with material MUST log each search, each candidate, and what was chosen and left out, before its `prompt`.
  Proof: test `TestEveryKindIsReadBack`
  Proof: test `TestQuestionWithPassages`
- R-028: Reading a log MUST leave out a last line that was not finished, and MUST refuse a bad line or another version of the schema.
  Proof: test `TestReadingADamagedLog`
