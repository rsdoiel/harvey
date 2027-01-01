
## Bugs

> Entries below that mention llamafile or llama.cpp (their code, tests and `backend_*` files) are history: both backends were
> removed (workspace DR-0033), and the files and tests they name no longer exist.

- [ ] **An ambiguous model name at startup: the unattended exit code, the message, and the answer not being remembered.**
  Found 2026-11-02 in D7 (`llama3.2:3b` is installed on both servers of this Pi); first written up wrongly as a defect, corrected
  the same day after testing at a terminal. What DR-0030 item 6 says is what happens: at a terminal harvey asks ("`llama3.2:3b` is on
  more than one engine: [1] ollama/llama3.2:3b [2] hailo/llama3.2:3b") and unattended it exits **2**, as does `/model use` with the
  bare name in a piped session. What is left, small: (a) DR-0003 (workspace) would class a value read from `harvey.yaml` as 78
  (config), DR-0030 (harvey, 2026-10-07) chose 2, so decide which governs; (b) the unattended message names no source, so a person
  who set nothing on the command line has to guess it is `ollama.model` in `agents/harvey.yaml`; (c) the answer at the terminal is not
  remembered, so someone who always wants the CPU model is asked at every start, and the prompt could say that writing
  `ollama/llama3.2:3b` in `harvey.yaml` stops the question. Reproduce (a) and (b) with that yaml and `echo /exit | harvey`.
- [~] **PARTLY DONE 2026-11-03 (uncommitted): display built on DR-0049 item 6** (`service_display.go`, tests `service_display_test.go`): `Connected`, `/status`, `/model`, `/model list`, the picker and the `/kb draft` header show the bare model with one service and `service/model` with two (the form `/model use` and `-m` accept; the old `model (hailo)` could not be typed back). Log fields done the same day (`service`, `engine`, with `backend` kept; `modelRefOf` in `sessionlog_agent.go`; test `TestLogFields_ServiceAndEngineOnEveryModelRecord`). **2026-11-04 (uncommitted until the commit that follows this edit): `services:` built** — read and checked in `services_config.go` (exit 78 for a reserved, slashed, duplicate or unusable entry); `ModelSummary.Service` beside `Engine`; `listFamilyModels` lists configured services; `a.parseModelRef`, `matchModel` and `requireInstalled` take `service/model`; `setServiceModel` selects a model on a configured service (`-m`, `/model use`, picker, an alias whose `engine` is a service name; down = exit 69, no fallback); `serviceCount()` counts them and the display names the service, not the kind; capability rows are keyed `service/model`. **2026-11-04 (later): `draft.model` checked at start-up** (a warning, not a stop: `checkDraftModel`), and `service/model` now really resolves for `/kb draft` (it reached only aliases before; `resolveDispatchTarget`), restoring the service and backend afterwards. **2026-11-05: the cache-key migration needs no code** (the default services are named after their engines, so `modelKey` already gives old rows their keys; a configured service's name cannot be `ollama`, `hailo` or contain a slash, so `service/model` cannot collide with an old row; pinned by `model_cache_legacy_keys_test.go`; DR-0049 item 8 is met without a migration). Still to do from DR-0049: pulling a Hailo model over the network onto a configured service; the `/kb draft @NAME` restore resetting `a.Backend`; `services:` as the home of the per-service window and prompt limits. Original entry: **Two model services on one machine: carry the engine through every model call, and show it only when there is a choice.**
  **Waits for workspace-tier harvey DR-0049 (`proposed`, 2026-11-03):** a model lives on a named service (`service/model`), the display test becomes "more than one service", and the log carries `service` and `engine`. Build on that record, not on the engine-only wording below.
  Raised 2026-11-02 (author's question: Ollama on the CPU beside hailo-ollama for the AI HAT+ 2, common with an accelerator,
  absent on CPU-only machines). Today the engine is a label on the model (`engine/model`, DR-0030) and detection adds options without
  overriding a choice; the label is lost on the way to the log, the banner and the draft header (the entry above). (1) Record the
  engine on every model call in its own field (session log `session_start`, `model_switch`, `BeginModelCall`, the `/kb draft` header,
  the status line) from one source, not by parsing `Name()`; a test fails if two of them disagree for a hailo client. (2) Show the
  engine only when more than one is configured or detected: with one, the display stays as it is and a CPU-only user never sees the
  word "ollama"; with two, `Connected`, `/status` and `/model list` always name it. Test both: a CPU-only workspace (no `hailo.url`,
  no `/dev/hailo0`) prints no engine word, a workspace with both always does. Related: the ambiguous-name entry (answer not
  remembered) and the next entry. Choosing an engine by job is the next entry.
## Action Items

- [ ] **Skill and command files must be valid YAML; harvey stops reading the invalid kind (found 2026-11-26, frontmatter F1).** The author's rule: any YAML the workspace supports conforms to actual YAML, so `yq` and other YAML tools can be used in debugging. `parseSimpleYAML` (`skills.go`) accepts an unquoted colon inside a value, e.g. `description: Wrap up the session (MODE: quick | full)` or `description: Primary programming language. Accepted values: "go" or "typescript".`; yaml.v3 and PyYAML both refuse these. Six files in the workspace are affected: `.claude/commands/wrap-up-session.md`, `agents/skills/fountain-session/SKILL.md`, `agents/skills/setup-codemeta-for-experiment/SKILL.md`, and the copies `harvey/agents/skills/fountain-session/SKILL.md`, `macmini-rd.local-agents/skills/fountain-session/SKILL.md`, `macmini-rd.local-agents/skills/setup-codemeta-for-experiment/SKILL.md`. To do, test-first: (1) quote or block-scalar the offending values in those files (a value with `: ` inside needs quotes or `|`/`>`); (2) a test that every `SKILL.md` and command file in the repository and the workspace parses with yaml.v3, so a new invalid one fails the suite; (3) replace `parseSimpleYAML` and `extractFrontmatter` with `frontmatter.Meta` and `frontmatter.Strip` (frontmatter plan F7), keeping the `variables:` block reading; (4) report an invalid skill file as a data error (exit 65, workspace DR-0003) naming the file and the YAML message, not as a skill with missing fields. Needs frontmatter v0.0.1 tagged for step 3; steps 1 and 2 can go first. Plan: `agents/projects/frontmatter/plans/frontmatter-plan.md`, F7.

- [ ] Review https://medium.com/ai-engineering-simplified/the-anatomy-of-an-ai-agent-harness-2bf7d9379fb4?sk=v2%2Ff3bb8552-a673-4020-972d-cee1ff768cf5 and determine if there are helpful insights for Harvey. Also review the citations at the bottom of the post

- [ ] **A large tool result makes a CPU-only turn time out: `file_tree` returned 65 KB and the next request died at the 10-minute limit.** Found
  2026-11-06 on wren (Pi 5, CPU only), `qwen3.5:4b`, harvey 0.0.20 `cd480d8`, non-interactive run. After two empty `recall_knowledge` results the model
  called `file_tree` with no arguments (65,570 bytes, about 16-20 K tokens, kept as a blob); the next request was sent at 22:27:42 UTC and failed at
  22:37:42 with `Post "http://localhost:11434/api/chat": context deadline exceeded (Client.Timeout exceeded while awaiting headers)`, which is the
  `ollama.timeout: 10m` in `harvey.yaml`, exactly. At the measured 19-20 prompt tokens a second a prompt that size needs about 14 minutes. The turn
  ended with no answer and the process exited 69. Consider: a size cap on any one tool result (truncate with a "N more entries, narrow with
  `path`" note, as `search_files` already stops at 100 matches), a default depth for `file_tree`, and a timeout that follows the measured prompt
  speed or tells the operator what is slow instead of waiting for headers. Review the exit class against workspace DR-0003: a timeout where retrying
  may succeed reads as `temp_fail` (75), not `unavailable` (69); decide and test through the dispatcher.

- [ ] **The kernel OOM-killed harvey during a `qwen3.5:4b` tool loop on wren; harvey's own memory is not accounted for.** Found 2026-11-06 on wren
  (Pi 5, 16 GB, 16 KiB pages, CPU only), harvey 0.0.20 `cd480d8`, `/model use qwen3.5:4b` mid-session, then "What did we decide about retiring
  harvey's memory store?". Evidence: `dmesg`: `Out of memory: Killed process 19937 (harvey) total-vm:19673072kB, anon-rss:10619568kB`, about
  22:00 UTC, 30 s after the last logged event; in the same table `llama-server` held 3.9 GiB, `claude` 0.07 GiB, `ollama` 0.02 GiB, so harvey
  itself was about 10 GiB and the model runner about 4 GiB. The session log is 24 KB and its blobs 68 KB, and each request is about 5.5 KB, so the
  growth is not the recording or the prompts; the cause is probably `search_files`. A clean rerun of the same question on
  `qwen3.5:4b` (watchdog script, 15 minutes) kept harvey at 25-81 MB the whole time, so a long tool loop alone does not grow it. The last event before the
  kill was `search_files` with no `path` (the whole 22 GB workspace), and its walk in `builtin_tools.go` does `os.ReadFile(path)` on every file and
  only then `isBinary(data)`, then `string(data)` copies it again, with no size limit; the workspace holds files over 200 MB (a gguf, a safetensors,
  llamafile, torch `.so`, two rag `.db`). Confirm test-first: a temp workspace with one large file, assert the search does not read it whole (check
  the extension or size first, read only a prefix for the binary test, and stream the lines); also skip `Reference/`, `.venv` and `models-cache`.
  The user cgroup on wren delegates only `cpu` and `pids`, so `systemd-run -p MemoryMax=` is not enforced there; use a watchdog.
  **`search_files` fixed 2026-11-06 (uncommitted at the time of writing):** it now reads 512 bytes for the binary test, skips and names text files over
  8 MiB (`maxSearchFileBytes`), and streams the rest; tests in `search_files_memory_test.go` (5, all green, whole suite green). On the real 22 GB
  workspace the pattern from the crash took 12 s and peaked at 20 MB. **`read_file` fixed the same day (uncommitted at the time of writing):** it read the whole file and then cut the output
  (512 MiB allocated for a 256 MiB file); now it sniffs 512 bytes (a binary file gets a one-line message, not garbage), reads at most the output cap plus
  one byte and says the file's size in the truncation note, and refuses to chunk a file over 64 MiB (`maxChunkFileBytes`) before asking the operator;
  `read_file_memory_test.go`, 6 new tests; on a real 14.9 GB safetensors file peak memory was 7 MB. `write_file` was checked and is fine (its read is
  the format check of the file it just wrote, at most 10 MiB). **Still open:** the memory-aware window and per-turn accounting above, and the readers
  where the operator names the path (`/read` and `file_inject.go`, `commands.go:1919` and `:2350`, `pipeline.go`, `plan.go`): lower risk, not yet checked. Only harvey
  was killed; the machine and Ollama stayed up, so the kernel's choice was right. The memory-aware window (`window.go`, design
  `memory-aware-context-window-design.md`) sizes the model's context from the memory available when the model was selected (60%), but it sees only
  the runner's cache: it cannot see harvey's own growth, and it is read once, not again when the desktop, other programs or a second loaded model
  take memory. Consider: re-reading `MemAvailable` before each request, a headroom for the OS and desktop, counting a second resident model
  (`qwen2.5:3b` was still loaded), and a guard that stops a turn when harvey's own RSS passes a limit.

- [ ] **The tool loop does not stop when it is getting nowhere.** Found 2026-11-06 on wren with `qwen3.5:4b`: 7 tool rounds in one turn
  (5 `recall_knowledge` with a new query each time, then 2 `search_files`), every model response with empty text, 40-50 s a round, and no sign the
  loop would end; the process was OOM-killed before any limit applied. `ErrToolLoopExceeded` exists in `tool_executor.go`; find its limit and why it
  did not fire, and consider stopping on repeated empty or no-match results and telling the model to answer from what it has.

- [ ] **`recall_knowledge` returns the wrong record or nothing for a long natural-language query.** Found 2026-11-06 on wren, kb 0.0.30 with a
  populated knowledge.db: "retiring harvey's memory store" returned `kb:record:135` (an OBNC run-time model record), "memory store retired removed
  deprecated" the same record, and three more queries matched nothing, while `/kb concept recall "memory store"` finds concept `memory` and the
  DR-0037 hand-off sections. Recall matches concept names, so a model that phrases a sentence misses; the tool description and the empty-result text
  could say to try one or two concept words (`kb concept list`), or the tool could fall back to full-text search when no concept matches.
  **Sharper after the 2026-11-06 rerun (after the file-tool fixes, harvey stayed at 25-86 MB):** the answer is in the kb, as accepted record
  `harvey/DR-0037` ("Retire the memory store…"), and `kb search "memory store"` finds it, but `kb concept recall "memory store"` does not return it: its
  hits for concept `memory` are document gists and sections that are unreviewed or unsummarized (`FormatKBRecallHit` drops a hit with no excerpt),
  and the only record that survives is the unrelated `kb:record:135`. So the model made 9 tool calls (7 `recall_knowledge`, 2 `file_tree`, one refused
  because `agents/` is off-limits to tools) in 7 minutes and never answered. Fix candidates: tag DR-0037 (and other accepted records) with the concepts a
  question would use; let `recall_knowledge` fall back to FTS (`kb search`) when concept recall yields nothing displayable; and stop the loop after N
  empty or repeated results.

- [ ] **The startup banner still advertises `/memory mine`.** Found 2026-11-06 on wren: `39 session(s) unmined — /memory mine to extract learnings`
  prints at every start (`commands.go:679-687`), and `/memory` and the miner are still registered. Drop the banner, and the `/memory` command, when the
  DR-0037 removal lands.

- [ ] **`/kb` with an unknown verb prints the whole `kb(1)` manual.** Found 2026-11-06: `/kb recall memory store` returns `kb: unknown verb "recall"`
  followed by the full manual page in the `kb_result` output. It should be the one-line error plus a hint (the usual cause is
  `/kb concept recall`). The command is logged with `status: usage`, which is right.

- [ ] **Small models do not reach the knowledge base, and one told the operator to use a command that does not exist.** Found 2026-11-06 on wren,
  `qwen2.5:3b`, kb 0.0.30, a populated knowledge.db. Asked "What did we decide about retiring harvey's memory store?", the model never called
  `recall_knowledge` (15 tools offered, no tool-call event), `kb: []` was empty in the request, and twice it answered that the kb keeps nothing between
  sessions and suggested `/kb recall`, which is not a kb verb. Decide: whether to inject recalled kb text at the start of a turn, and whether the
  prompt or the `recall_knowledge` description should name `/kb concept recall`. Retest with `qwen3.5:4b` and `granite4.2:3b` first.

- [ ] **Does the output of `/kb ...` reach the model's context?** Found 2026-11-06: the `kb_result` event has `items: []` even when
  `/kb concept recall "memory store"` succeeded. Check whether a follow-up prompt includes the recalled text (the next `model_request`'s `kb` field or
  its body blob). If not, the operator has no way to make a recall usable except by retyping it.

- [ ] **`harvey.yaml` names a model that exists only on harvey.local.** Found 2026-11-06 on wren: with no `-m`, harvey fails with
  `no hailo-ollama server found; start it with: systemctl --user start hailo-ollama`. Not a bug as such, but the file is tracked and is shared by
  both machines; a per-machine override (or a documented `-m` habit) is needed. Check whether `harvey` has, or should have, a way to point at a
  different config file.

- [ ] **Two write-offer mechanisms fire for the same reply in an interactive session.** Found 2026-10-30 while testing the
  Fountain rendering of write offers. For every fenced block in a reply, `runChatTurn` first asks "[Write LANG block N/M to
  file? Path (or Enter to skip)]" (`terminal.go`, the "Code-block extraction" branch) and writes the block to whatever path is
  typed; then `autoExecuteReply` offers each *tagged* block (` ```text:out/a.txt `) with the Write box (yes / no / all / quit).
  A tagged block is therefore offered twice, and the first prompt shows the fence's `lang:path` label as if it were the
  language. A scripted answer meant for the box (`y`) is taken as a path by the first prompt (it wrote a file named `y`). Not
  changed; to decide whether the first prompt should skip blocks the second one handles. Neither prompt runs without a
  terminal (`interactive`).

- [ ] **`harvey check` and/or `harvey update` for a stale `harvey.yaml`.** Raised by the author 2026-10-30, to be done later
  (not now). Several accepted decisions leave existing `harvey.yaml` files out of date: workspace policy DR-0043 (the
  `safe_mode`, `allowed_commands` and `permissions:` are all ignored in favour of `policy:`), DR-0042 (routes of the removed cloud kinds, `s3://` uses), and DR-0033/DR-0035/DR-0037 (llamafile and llama.cpp
  sections, `rag:` and `memory:` settings). A `harvey check` would report a stale file and what to change; a `harvey update`
  would rewrite it. Undecided: one verb or both, and whether `update` writes in place or prints a diff. Constraints:
  harvey already rewrites `harvey.yaml` whole whenever it saves memory settings or aliases (`SaveMemoryConfig`), so `update`
  must not drop keys it does not know; exit codes per workspace DR-0003 (`check` is 0 when current, 1 when it reports
  drift, 78 when the file is wrong); the verbs sit with `init`, `help` and `completion` in `cmd/harvey`. Needs a design
  brief before code.

- [ ] **Bump `go.mod` to `knowledge` v0.0.27** (released 2026-10-25; harvey requires v0.0.26). A bug fix release with no
  breaking API change. Two things to look at when bumping: `kb.IngestDocument` (used in `learn_ingest.go` and
  `learn_concepts.go`) now returns `TagWarnings` for a wikilink or keyword it skipped, which `/kb learn ingest`
  does not print yet (the field is new and optional, nothing breaks); and `kb.AddSource` (`commands_kb.go`) makes a
  title one line and refuses a control character (an `ErrInvalid` error, as a blank title already was). Run `go mod tidy` and the suite.
  See `knowledge/CHANGES.md` "v0.0.27" and knowledge DR-0087.

- [ ] **Design spike: AI HAT+ 2 (Hailo-10H) as a fourth Harvey backend.**
  Blocked on the hardware arriving — a Raspberry Pi 5 16GB, the AI HAT+ 2
  and a 256GB SD card (OS and models) were ordered 2026-10-02 and have not
  yet arrived (parts list: `../Harvey-Project-Parts-List.txt`). When it
  does, start by testing the models listed in *AI Projects with Raspberry
  Pi* (Hattersley & Jepson, 2026; `../AI_Pi_Projects_Lessons.md`).
  `hailo-ollama` (the HAT's local server) exposes `/api/pull` and
  `/api/chat` on port 8000 with the same streaming JSON shape
  (`done`/`eval_count`/`done_reason`) as Ollama's own API on 11434 — the
  spike is to confirm how close that compatibility actually is and
  whether it can reuse `backend_ollama.go` pointed at a different
  URL/port, or needs its own `backend_hailo.go` alongside
  `backend_llamafile.go`/`backend_llamacpp.go`. Model choice is
  constrained to Hailo's curated set (deepseek_r1_distill_qwen:1.5b,
  llama3.2:3b, qwen2.5-coder:1.5b, qwen2.5-instruct:1.5b, qwen2:1.5b — all
  smaller than Harvey's current CPU-only lineup), so this is an
  offload/speed play, not a capability upgrade. See `agents/knowledge.db`
  project `harvey`, observations 423 (original near-drop-in-backend idea),
  444 (unrelated dual-model arbitration hypothesis, same session), 445
  (book review this spike is drawn from), and 446 (parts list).

  **Status 2026-10-06:** hardware arrived and set up as harvey.local. First
  answer (kb observation 370): for chat, `backend_ollama.go` works unchanged
  against hailo-ollama on `:8000`, so no `backend_hailo.go` is needed to get
  started. The gaps (tools, embeddings, tokenize, prompt size, catalog) are
  capability awareness inside the Ollama path, tracked in the items below and
  under Bugs. DR-0029 stays proposed until those are settled.

- [ ] **Mining on small models.** `/memory mine` now reads a large session in parts (2026-10-08), but the
  instructions (`minerSystemPrompt`, about 2.3 KB) alone exceed the 700 token seed for llama3.2 on Hailo, so that
  model is reported as unable to mine. Write a compact instruction variant for models with a small known limit.
  Also: hailo-ollama wedged (empty replies, even to "Say hi.") after a run of failed requests during the first live
  chunking test and needed `systemctl --user restart hailo-ollama` (kb 378); check whether the miner's failed
  whole-session attempt, or its request rate, triggers it, and consider remembering the size that worked per
  model so the first attempt is not a known failure. `/memory mine` with no path still takes only the newest
  unmined session per call.
- [ ] **Confirm `/model` works end to end against hailo-ollama.** hailo-ollama
  0.5.1 runs as a user systemd unit on `:8000`, and `agents/harvey.yaml` points
  `ollama.url` at it. Chat works; the rest of `/model` has not been checked.
  Walk every `/model` subcommand (`list`, `use`, `show`, `status`, `stop`,
  `clean`, `mode`, `alias` and the picker) and record what works, what fails
  and how. Known so far (kb observations 365, 367, 369):
  - **Listing.** `/model list` shows only pulled models (`/api/tags`); see the
    catalog item below.
  - **Tools.** Any `/api/chat` carrying `tools` gets HTTP 500; see Bugs.
  - **Embeddings, tokenize, ps.** `/api/embed`, `/api/tokenize` and
    `POST /api/ps` return 404. Check what `/model status`, `stop` and
    `CountTokens` do when these endpoints are missing.
  - **Content type.** Every POST must carry `Content-Type: application/json`,
    or oatpp returns 500 "No suitable mapper".
  - **Prompt-size limit.** llama3.2:3b fails past about 3,300 characters of
    system prompt; see Bugs and the prompt-size item below.
  For each of the five curated models (deepseek_r1_distill_qwen:1.5b,
  llama3.2:3b, qwen2.5-coder:1.5b, qwen2.5-instruct:1.5b, qwen2:1.5b), record
  in the model cache whether it handles prose tools, tagged blocks and
  embeddings, and measure its prompt-size limit. Bugs found go under Bugs,
  test-first.

- [ ] **Per-model prompt-size limits.** Measured 2026-10-07 (kb 377): the cap is
  on the WHOLE prompt (system + history + new message), not the system prompt;
  llama3.2:3b on hailo-ollama passes at 3,000 characters and fails at 3,300 with
  HTTP 500 "read failed". Harvey's own prompt is 6,249. Three layers, in order:
  Related: a client that abandons a request wedges hailo-ollama until it is
  restarted (kb 378); a request that outlasts `ollama.timeout` does this.

- [ ] **Support the standard `-help`, `-version` and `-license` options, as in the author's other Go
  programs (`kb`, `fountain`, `fdx`, `osf`, `scripttool`).** `cmd/harvey/main.go` takes `-h`, `-help` and
  `--help`, but for the other two only `-v`/`--version` and `-l`/`--license`: `-version` and `-license`
  (single dash, long name) are rejected as `Unknown flag`. Accept `-help`, `--help`, `-version`,
  `--version`, `-license` and `--license`, keep the short forms working, and make `harvey help`,
  `harvey.1.md`, the help text and `completion.go` (`completionImmediateOptions`) list the same names.
  Test first (DR-0007): drive the real `run` entry with each spelling and expect exit 0 and the
  version/licence text; then check the exit codes against DR-0003. Also check `cmd/assay` for the same
  options. Added 2026-10-20 at the author's request.

- [ ] **Move the interactive session to the `repl` module** (github.com/rsdoiel/repl), once `repl` is
  complete. harvey is one of its two primary use cases. Added 2026-12-31 at the author's request.
  - [ ] Replace the `termlib.LineEditor` loop in `terminal.go` with a `repl` line handler. Send command and
    model output to the handler's session, and set the changing prompt with `Session.SetPrompt`.
  - [ ] Move the mid-command questions (yes/no prompts, offering to write code blocks to files) onto
    `repl`. It has no way to ask one yet. The questions themselves may change when harvey is
    reviewed and simplified, after `repl` is ready.
  - [ ] Keep line history (`agents/harvey_history`) and tab completion (`buildCompleter`). `repl` has
    neither yet.
  - [ ] Replace the `signal.Notify` interrupt handling with the handler's context (cancel, abort), and call
    `Checkpoint` where a long command can pause.
  - [ ] Check that spinners, progress lines and colour display correctly: `repl` keeps style escapes and
    carriage returns and drops cursor movement.
  - [ ] Keep piped and unattended sessions on a plain path with the same exit codes; `repl` is full screen.

## Follow-ups from completed items

- [ ] Hailo prompt budget: a tighter window share for `llama3.2:1b`; the silent-loss check has not been run on `deepseek_r1`.
- [ ] Hailo tool calls (qwen3): find where the window gives out beyond the three-tool subset, repeat the `search_files` choice probe, run with `-race`.
- [ ] Decide whether the drafter takes the engine's prompt limit or an explicit `hailo.context_length`, and test it through a hailo-labelled client.
- [ ] `draft.model`: decide between a new decision record and an amendment to DR-0030; `learn_model` is not done.
- [ ] The tool loop (`RunToolLoop`) does not retry an oversize prompt on smaller copies.
- [ ] assay: amend DR-0051 for its four deviations, run the Go and SQL rows, use more than three runs for tool-call, consider `assay report DIR`.
- [ ] Skills: compare `ScanSkills` with the current skills specification; a model-driven way to load a skill.
- [ ] On macmini-rd.local, check whether the 2026-07-27 database fixes and merge commit `e418c8e` still need applying or pushing.
