
## Bugs

- [x] **DONE 2026-11-05: no code defect; the assay binary was stale.** `bin/assay` (built 2026-10-20, before workspace DR-0033) still printed `-llamafile`/`-llamacpp`; `cmd/assay` was already Ollama-only. Rebuilt with `make`; the llamafile/llamacpp design and plan docs moved to `agents/projects/harvey/archive/`. Hailo support is the Action Item below (DR-0051).

> Entries below that mention llamafile or llama.cpp (their code, tests and `backend_*` files) are history: both backends were
> removed (workspace DR-0033), and the files and tests they name no longer exist.

- [x] **DONE 2026-11-04: hailo prompt budget never exceeds the window.** `promptTokenLimit` clamps a stored or learned limit to the engine's window share (`engineWindowCeiling`, 1,740 tokens on hailo, less the tool definitions sent to a qwen3 opt-in model); `assembleLimit`'s window branch does the same. A limit learned from a retry after an HTTP 500 (far past the window) used to win. The drafter already budgeted to the window (`DraftBudget`, 2,048 less 700). Tests `hailo_prompt_ceiling_test.go`. Silent loss was checked on the other models (`notes/hailo-ollama-api.md`, question 5): all three qwen2/qwen2.5/llama3.2 lose it, llama3.2:1b earliest (borderline at 85%); qwen3 gives HTTP 500. Open: a tighter share for `llama3.2:1b`; `deepseek_r1` not run.

- [x] **DONE 2026-11-04: hailo structured tool calls, opt-in per model (workspace-tier harvey DR-0050).** `qwen3:1.7b` only, sent the read-only subset `read_file`, `list_files`, `search_files` (`EngineCaps.NativeToolModels`/`NativeToolNames`, `nativeToolModel`, `nativeToolSubset` in `engine_caps.go`; name and argument keys trimmed, an unoffered name is no call, in `ollama_chat.go`; `toolsReliable` in `file_inject.go`); tests `hailo_native_tools_test.go`; checked end to end on the card. Open: where the window gives out beyond the 3-tool subset (write_file, run_command are not sent); a repeat probe of qwen3's search_files choice; `-race`.

- [ ] **An ambiguous model name at startup: the unattended exit code, the message, and the answer not being remembered.**
  Found 2026-11-02 in D7 (`llama3.2:3b` is installed on both servers of this Pi); first written up wrongly as a defect, corrected
  the same day after testing at a terminal. What DR-0030 item 6 says is what happens: at a terminal harvey asks ("`llama3.2:3b` is on
  more than one engine: [1] ollama/llama3.2:3b [2] hailo/llama3.2:3b") and unattended it exits **2**, as does `/model use` with the
  bare name in a piped session. What is left, small: (a) DR-0003 (workspace) would class a value read from `harvey.yaml` as 78
  (config), DR-0030 (harvey, 2026-10-07) chose 2, so decide which governs; (b) the unattended message names no source, so a person
  who set nothing on the command line has to guess it is `ollama.model` in `agents/harvey.yaml`; (c) the answer at the terminal is not
  remembered, so someone who always wants the CPU model is asked at every start, and the prompt could say that writing
  `ollama/llama3.2:3b` in `harvey.yaml` stops the question. Reproduce (a) and (b) with that yaml and `echo /exit | harvey`.
- [x] **FIXED 2026-11-03 (uncommitted).** Startup now checks `-m` / `ollama.model` against `/api/tags` of the engine it names (`requireInstalled`, `model_name.go`): unattended it exits 66 (no_input) naming the model and what is installed; at a terminal it says so and offers the picker; a server that cannot be asked, or a named engine that is down (still 69), is unchanged. `/model use` already answered "not found". Tests: `startup_model_missing_test.go`. Checked on harvey.local against hailo-ollama 5.4.0 (`hailo/llama3.2:3b`, gone since the upgrade, exits 66). Original report: **Harvey says "Connected" for a model that is not installed.** Found 2026-11-01 (a mistyped `qwen2.5:rb`) and again in the
  hand-off of that day: startup prints `Connected: qwen2.5:rb` and only the first prompt fails (HTTP 404). Check at startup, and at
  `/model use`, that the chosen model exists on the server (`/api/tags`; hailo-ollama answers it too), and say so plainly if not.
  Reproduce through the real startup with a name the server does not list; expect a message naming the model and the models that are
  installed, not "Connected". Mind the exit code for a non-interactive session (DR-0003: no such model is 66 or 69, decide which).
- [x] **FIXED 2026-11-03 (uncommitted).** `OllamaChatClient.Name()` now follows the client's engine, so `session_start`, `model_request`, the `/kb draft` header and the banner agree for a hailo client; the `/kb draft @NAME` restore and pipeline `@mention` clients keep the engine (the restore used to rebuild an Ollama client at `ollama.url`). Tests: `engine_label_test.go`. Not done: `model_request.engine` as its own field (the label is still "engine (model)" parsed by `backendFromClientName`), and a `status`-line check. Original report: **The startup banner and the drafting header call a hailo-ollama model "ollama".** Found 2026-11-02 in D7. With
  `ollama.model: hailo/llama3.2:3b` in `harvey.yaml` the banner says `Connected: llama3.2:3b (hailo)` while the session log says
  `backend: "ollama"` in `session_start`, and the request is built for the Ollama backend; only `/model use hailo/...` logs a
  `model_switch` to `hailo`. Separately, `/kb draft` prints `with ollama (llama3.2:3b)` and the log labels the request `ollama` for
  a hailo-ollama client, because the label comes from `Name()` ("Ollama (MODEL)") and backend names are derived from it
  (`backendFromClientName`). Which server answered is therefore not readable from the log. Decide whether the label should carry the
  engine; at the least the banner and `session_start` must agree.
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
- [x] **BUILT 2026-11-03 (uncommitted): `draft.model`** (`draft: {model:}` in harvey.yaml, `Config.Draft.Model`; `/kb draft` takes `@NAME`, else `draft.model`, else the session model; a down service is 69 with no fallback). Tests: `draft_model_setting_test.go` (precedence, unset, service down, yaml), checked by breaking the precedence on purpose. Docs: `CONFIGURATION.md`. Not done: `learn_model` (`/kb learn draft`) is separate and unchanged; the value is not validated at startup. Original entry: **Choose the engine by job: a `draft.model` setting (design in progress, 2026-11-02).** Decided with the author so far: the
  choice is per job, not one session default; the jobs with their own setting are chat (`ollama.model`, exists) and drafting
  (`draft.model`, new); embeddings stay Ollama-only and need none; an unset `draft.model` means the session's chat model, so nothing
  changes for anyone who sets nothing and a CPU-only user sees no new setting (when that model is on hailo the draft header names the
  engine). Also decided (2026-11-02): `/kb draft @NAME` beats `draft.model`; a `draft.model` naming an engine that is down stops with a
  message and exits 69 unattended, never a silent fallback (hailo wedges if a request is abandoned); the value is `engine/model`, as
  DR-0030. Still to decide: a new DR or an amendment to DR-0030.
- [x] **FIXED 2026-11-03 (uncommitted).** The hailo engine row now carries `Window: 2048` (`engine_caps.go`), used as the model's own window when the probe finds none (`fixWindowLimit`), so `/kb draft` no longer says "window not known, 2048 assumed" and the log records `window.source: "model"`. The prompt limit past which the server answers HTTP 500 is higher than the window and not what the budget should use: a prompt between the two is silently not read (`notes/hailo-ollama-api.md`). Tests: `hailo_window_test.go`. Original report: **A hailo-ollama model has no known context window, so every pass is sized for 2,048 tokens.** Found 2026-11-02 in D7:
  `window.source` is `unknown` and `/kb draft` says "window not known, 2048 assumed". hailo-ollama has no `/api/show` window and the
  `llama3.2:3b` prompt limit is about 3,000 characters (`hailo-ollama-api.md`). The log's budget says `limit 700, limit_source
  prompt_limit`, so the budget exists for chat but the drafter does not use it. Decide whether the drafter should take the engine's
  prompt limit, or an explicit `hailo.context_length`, and test through a hailo-labelled client.


- [x] **FIXED 2026-10-08** (`write_offer_input.go`, tests in
  `write_offer_input_test.go`): a line that is a command (`/exit`, `!ls`, any
  registered `/name`) given at a write offer is handed back to the REPL through
  `Agent.pendingInput` and ends all offers; end of input ends them; at the box
  prompt only Enter, y and yes approve (any other text used to count as yes).
  Decided with the author: an absolute path stays re-rooted inside the workspace
  (`resolveWorkspacePath`: `/etc/x` is `<workspace>/etc/x`; `..` escapes and symlinks
  are refused), which already keeps the real `/etc` and the workspace parent out of
  reach, so no extra refusal is needed. Non-terminal sessions keep their write
  offers, which is useful for automated tests; revisit when the Oberon-style
  frontend lands (event-driven REPL brief). Original report: **The write-offer
  prompt takes the next input line as a file path and
  writes it.** Found 2026-10-07 piping `Say hello...` then `/exit` into harvey:
  the reply held a fenced block tagged `bash:testout/hello.bash`; the "Write ...?
  Path (or Enter to skip)" prompt read `/exit` as the path and Harvey printed
  `wrote 0 bytes to /exit`, creating an empty `exit` file in the workspace root
  (an absolute path was mapped inside the workspace). Two faults: a line meant as
  a command answered the prompt, and `/exit` was accepted as a path. Reproduce
  through the real prompt with piped stdin; expect no file written and a
  refusal of an absolute path. Also check the prompt's non-interactive default.
- [x] **FIXED 2026-10-07** (`ErrStreamTruncated`, exit class io; tests in
  `chat_stream_failure_test.go`). **A failed or truncated chat stream shows as an empty reply, not an
  error.** Found on harvey.local 2026-10-06 (kb observation 367): when
  hailo-ollama closes `/api/chat` with no data (llama3.2:3b past its prompt
  limit), harvey prints nothing, records a 0-token reply, and the `--debug` log
  shows `llm_response` with no error. Reproduce with an `httptest` server that
  closes a chunked response early, through the real chat path; expect an error
  the user sees and a recorded failure.
- [x] **FIXED 2026-10-07.** `--ollama` and `-m/--model` were overridden by `agents/harvey.yaml`; the flags now set `Ollama.URLExplicit`/`ModelExplicit`, which `LoadHarveyYAML` honours. Tests: `cli_override_test.go`, `cmd/harvey/cli_override_test.go`. Original report: 
  `flagSpecs` in `cmd/harvey/main.go` sets `cfg.Ollama.URL`/`Model`, then `Run`
  (`terminal.go:407`) calls `LoadHarveyYAML`, which overwrites both when
  `ollama.url`/`ollama.model` are set (`config.go:850-855`). Seen: `harvey
  --ollama http://localhost:8001` still connected to `:8000`, and `harvey -m
  qwen2.5-coder:1.5b` ran llama3.2:3b (kb observations 368, 371). The command
  line should win over the file.
- [x] **FIXED 2026-10-07.** The real cause was not the template markers alone:
  hailo-ollama's `/api/show` returns `"model_info": ""`, which made `ShowModel`
  fail to decode, so the probe never ran and the mode stayed `auto` with tools
  unknown. `ShowModel` now tolerates it, and `details.format == "hef"` probes
  as no tool support (the server 500s on any `tools` key, even `[]`). Tests:
  `hailo_probe_test.go`. Original report: **Tool support is read from the
  template, so hailo-ollama models get a `tools` array they cannot take.** hailo-ollama returns HTTP 500 for any
  `/api/chat` carrying `tools`. With llama3.2:3b in tool mode `auto`, harvey
  sent `tools` and every prompt failed with `provider_error: 500` until
  `/model mode prose` was set by hand (kb observations 365, 371). The likely
  cause is `FastProbeModel` trusting the template's tool markers; confirm that
  first, since the cached row showed `supports_tools` unknown. The probe should
  catch this, either by recognising the server or by a live tool test, and
  fall back to prose.
- [x] **FIXED 2026-10-06.** Switching to an Ollama model mid-session left the
  transcript naming the old model and stopped `--debug` logging LLM requests
  (kb observation 372; seen in `harvey-session-20261006-204135.spmd`). Cause:
  `setOllamaModel` (picker and `/model use NAME`'s fallback match), both `ollama`
  branches of `attemptModelSwitch`, and the Ollama `Restore` after a dispatched
  step each built a new client without the debug log; the picker path and
  `Restore` also wrote no `[[model switch]]` note. All four now go through
  `Agent.useOllamaClient`, which sets the model, wires the debug log and records
  the switch. Tests: `model_switch_ollama_test.go`, red first, through `/model use` and
  `resolveDispatchTarget`. **Fixed 2026-10-10:** `startLlamaCppModelPath` now keeps the
  debug log and records the switch (`model_switch_llamacpp_test.go`, red first).

- [x] **FIXED 2026-09-25.** `getting_started.md` was stale (21 registered commands missing, `/llamafile` and `/ollama` documented though no longer registered, `/kb` subcommands short). Command tables now come from the registry; the `/kb` registry entry itself omitted `learn`, `source`, `retract`, `cite`, `show` and `check-retractions` and is fixed (`kb_registry_test.go` keeps it in step with `cmdKB`).
- [x] **FIXED 2026-09-25.** `/model use NAME` only searched the registry and aliases, so an Ollama model could be reached only through the picker. It now falls back to every model `/model list` shows: exact name (case-insensitive), then a unique prefix; an ambiguous prefix lists the candidates. Tests: `model_use_name_test.go`.
- [x] **FIXED 2026-09-25.** (Original report below.) Cause: `nomic-embed-text` was not installed, and `MemoryStore.Save` wrote the memory file before embedding, so each failed save left an orphan `.fountain` file. `Save` now embeds first, writes nothing on failure, restores any prior file if the index write fails, and the error says to run `ollama pull MODEL`. Tests: `memory_save_atomic_test.go`. Two orphans from the report remain on disk in `agents/memories/tool_use/` (`tool_use_b39dd1.fountain`, `tool_use_760a04.fountain`); delete by hand.

```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Connected: Apertus (llamafile)
  /help for commands · /exit to quit
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

  25 session(s) unmined — /memory mine to extract learnings
  RAG has 514 chunk(s) but is off — /rag on to enable context injection
harvey > /memory list
project_fact_019f37             project_fact      -               0.5  safe_mode default allowed_commands now includes kb and man
workspace_profile_29074f        workspace_profile  -               0.5  Data Scientist — Laboratory
project_fact_84e77b             project_fact      -               0.5  Project: Laboratory
project_fact_4f8e21             project_fact      pattern         1.0  harvey/INSTALL.md is hand-maintained, not cmt-generated; installer.sh/ps1 removed (pre-release, no binary distribution yet)
harvey > /memory mine
Extracting memories from /home/rsdoiel/Laboratory/agents/sessions/harvey-session-20260924-143905.spmd …
LLM proposed 1 memory candidate(s). Starting review…

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
 Proposed memory 1 of 1
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
 Type:        tool_use
 Kind:        pitfall
 Description: Never use the '+' character in filenames to avoid shell parameter expansion issues.
 Action:      Use '-' or '_' instead of '+' in filenames.
 Tags:        shell, filenames, parameters
 Summary:     The '+' character in filenames triggers parameter expansion, leading to incorrect file handling by shells. This is a permanent shell behavior.

[a]ccept  [e]dit  [s]how similar  [r]eplace <id>  [f]ull view  [k]skip  [q]uit
> a
Error saving memory: memory store: save: embed: ollama embed: HTTP 404: {"error":"model \"nomic-embed-text:latest\" not found, try pulling it first"}

Done. Accepted: 0  Skipped: 0
harvey > /memory list
project_fact_019f37             project_fact      -               0.5  safe_mode default allowed_commands now includes kb and man
workspace_profile_29074f        workspace_profile  -               0.5  Data Scientist — Laboratory
project_fact_84e77b             project_fact      -               0.5  Project: Laboratory
project_fact_4f8e21             project_fact      pattern         1.0  harvey/INSTALL.md is hand-maintained, not cmt-generated; installer.sh/ps1 removed (pre-release, no binary distribution yet)
harvey > /memory mine
Extracting memories from /home/rsdoiel/Laboratory/agents/sessions/harvey-session-20260713-171056.spmd …
LLM proposed 1 memory candidate(s). Starting review…

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
 Proposed memory 1 of 1
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
 Type:        tool_use
 Kind:        pitfall
 Description: Always use the chunk-size parameter when processing large files with Qwen3.5-4B-Q5_K_S.
 Action:      Increase the chunk-size parameter when processing large files.
 Tags:        model, processing, chunk-size
 Summary:     Files over 800 characters without chunk-size cause errors. This is a permanent model quirk.

[a]ccept  [e]dit  [s]how similar  [r]eplace <id>  [f]ull view  [k]skip  [q]uit
> a
Error saving memory: memory store: save: embed: ollama embed: HTTP 404: {"error":"model \"nomic-embed-text:latest\" not found, try pulling it first"}

Done. Accepted: 0  Skipped: 0
harvey > /memory mine
Extracting memories from /home/rsdoiel/Laboratory/agents/sessions/harvey-session-20260706-172458.spmd …
```

- [x] **FIXED 2026-09-25.** `bufio.NewReaderSize(x, 1)` was used in six places to read a line without reading ahead, with comments claiming a one-byte buffer. `bufio` enforces a 16-byte minimum, so it swallowed up to 15 bytes of following input (verified). `newLineReader` (in `model_picker.go`) reads one byte per call and replaces all six sites. Tests: `line_reader_test.go`, mutation-checked.

- [x] **FIXED 2026-09-25: stale `/ollama` and `/llamafile` references.** Neither command is registered (`/model` replaced them), but about 30 places told users to run them. Now: runtime messages in `commands.go`, `commands_rag.go`, `commands_skill.go`, `plan_cmd.go`, `terminal.go`, `backend_startup.go` point at `/model use` or a shell `ollama` command; `helptext.go` (status, rag, inspect) and the generated pages `harvey-inspect/rag/status.7.md` follow; `harvey-model.7.md`, `-model-alias`, `-routing` hand-patched; `README.md`, `CONFIGURATION.md`, `ARCHITECTURE.md`, `models.md`, `model_guide.md`, `MODEL_CACHE.md`, `ROUTING.md`, `reference.md`, `user_manual.md` corrected. `harvey-llamafile.7` and `harvey-ollama.7` (.md and .html) are deleted: they documented commands that no longer exist. The `/ollama use|probe` tab completion moved to `/model alias add ALIAS MODEL`. `stale_commands_test.go` fails if any non-test Go file names either command again. Left as history: `CHANGES.md`, `DECISIONS.md`, the `*-design.md` and `*-plan.md` files, the release notes in `README.md`/`about.md`.
- [x] **FIXED 2026-09-25: Ollama models were probed only when an alias was saved.** A model chosen any other way (startup picker with the alias prompt declined, `/model use NAME`) had no cache entry, so `toolsReliable()` answered false and Harvey silently injected file contents instead of using tools; the alias-time probe also erased a `/model mode` override (`Set` replaces the row). `setOllamaModel` now probes on every selection through `probeOllamaModelAndCache`, carrying the tool mode over; no `/model probe` command (`ollama_select_probe_test.go`, DR-0004 `proposed`). `MODEL_CACHE.md` rewritten to match. **Update 2026-09-27:** `ThoroughProbeModel` now has one caller — see DR-0006 below.

- [x] **DONE 2026-09-27 (harvey DR-0006): closed out DR-0005's two deferred items, plus two more loose ends.**
  - `termlib` bumped to the `v0.0.9`+`354195d` pseudo-version (no `v0.0.10` tag exists; tagging it is optional, left to RSDOIEL). **Update 2026-09-27: RSDOIEL tagged and released termlib v0.0.10; `go.mod` re-bumped from the pseudo-version to the real tag, `go build`/`go vet`/`go test ./...` clean.**
  - `ThoroughProbeModel` wired into `/rag setup`'s embedder auto-pick (`confirmEmbedder` in `commands_rag.go`): the keyword guess is confirmed or corrected with one live `/api/embed` call before the store commits to it. Not wired into every `setOllamaModel` selection (rejected — extra request on every switch for a signal only RAG setup uses).
  - `--json` (`harvey.PrintJSONError`, `harvey.ExtractJSONFlag` in `exitcode.go`): both binaries accept `-json`/`--json` anywhere on the line and print a failing startup/flag-parsing error (or, for `harvey`, a failed non-interactive session) as `{"error","class","code"}` JSON on stderr, matching `kb`'s shape.
  - Scripted `harvey` exit codes: a non-interactive session (`keepFirstFailure` in `terminal.go`) now exits with the class of its first failed slash command or chat turn instead of always 0. `plan_cmd.go`'s two unclassified errors reclassified (`Unavailablef`, `Negativef`) as the first command family this covers.
  - **Follow-up DONE 2026-10-02:** every slash command handler now returns a classed error (phases 1-5: dispatcher; file/workspace; model/session/settings; memory/KB/RAG/skills/routes; the rest), checked by `exitcode_handlers_test.go` including two guards (a registry walk for unknown subcommands, a source scan for print-and-continue). Upgrade table in `CHANGES.md`. Remote ingestion (`ragIngestHTTP`, `ragIngestRemotePrefix`, `ragIngestS3Prefix`) now returns its first failure too, so `/rag ingest` with any source exits non-zero when something could not be ingested. Nothing from this pass is open.

- [x] **DONE 2026-09-27: adopted the workspace exit-code convention** (workspace DR-0003; the `kb` implementation is knowledge DR-0047 to DR-0049; harvey DR-0005). `cmd/harvey` and `cmd/assay` now exit 0 ok, 1 negative, 2 usage, 65 data, 66 no_input, 69 unavailable, 70 internal, 73 cant_create, 74 io, 75 temp_fail, 77 no_permission, 78 config — `exitcode.go`, `EXIT STATUS` in both manuals, `flags_test.go` enforcement. `--json` mode/error class was scoped out (neither binary has a `--json` mode yet).
  **Survey done 2026-09-25:** `exit-codes-survey.md` (baseline of 41 table rows, 20 harvey and 21 assay, decisions Q1-Q5, plan H0-H6). Plan: `exit-codes-plan.md`. **H0-H5 done 2026-09-25**, committed. **H6 done 2026-09-27**: `scripts/compare-exit-codes.py` + `scripts/README.md` (old-vs-new harness, modelled on `knowledge`'s, closed-port backend, `pgrep ollama` guard); run against the v0.0.16 baseline (`df39cfe`, via a throwaway `git worktree`) — 32 commands changed exit code, every one matching the survey/DR-0005 table exactly, no exit 70, no hang, no stray Ollama process. `harvey/decisions/0005-*.md` written and **accepted** by RSDOIEL. `CHANGES.md` `## Unreleased` has the upgrade table.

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

- [x] **DONE 2026-11-05: assay profiles models on Ollama and hailo-ollama and hints at a route** (harvey DR-0051, plan `agents/projects/harvey/plans/assay-profile-plan.md`, A0-A7). `service/model` targets and `--hailo`; corpus by capability with `tokens:`; checks `tool_call`/`no_tool`/`uses_tail`/`exact`; warm-up, `--runs`, `--timeout`, multi-name `--category`; the matrix, eight hint rules and `summary.json`. Profile run in `assay-results/assay-20261105-151700-profile/`, kb observation 623. Open: amend DR-0051 for four deviations (bare name stays on Ollama, progress on stdout, rules 4 and 5 refined); the Go/SQL rows (about 5 h at `--runs 3`); more than 3 runs for tool-call (the same code gave qwen3 8/12 then 4/12); an `assay report DIR` to re-derive hints from a saved `results.json`.

- [x] **DONE 2026-11-02: remove the workspace profiles (scheduled for the memory-store removal release, not before).** Added 2026-11-01 at the author's
  request. The onboarding profile choice ("Select [1-7]", Data Scientist, Technical Writer and the rest), `templates/profiles/`,
  `templates.go`, `/profile`, and the profile text injected at session start are guesses about what a user in each role needs; they
  confuse more than they help, and harvey should stay simple. They go with slice 4 of DR-0037, whose item 2 already drops them with
  onboarding and the factual memory types, so this is not a new decision, only the author's reason and a reminder that the profile
  choice also swallows the first line of piped input in a fresh workspace. They could come back as a feature if real usage data said
  what profiles users want. Waits on a release that carries the memory-store deprecation notice (hand-off 20261031, "Next steps").
  **Done 2026-11-02 at the author's request, ahead of slice 4:** the first-run prompt, `/profile`, `/memory profile`, the profile
  templates, `RunOnboarding`/`NeedsOnboarding`, the profile hand-off writer and the `Profile:` status lines are removed, and a
  leftover `workspace_profile` file is no longer injected. What still waits for slice 4 is the rest of the memory store.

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

- [x] **DONE 2026-10-23 (`skill_dispatch.go`, `commands.go` `registerSkillCommands`, `commands_skill.go` `loadSkill`; tests in `skill_direct_test.go`, red first).**
  Harvey no longer supports skills compiled to Bash/PowerShell; it uses a skill directly. Every skill is now a
  `/NAME [REQUEST]` command that loads the SKILL.md body (a non-empty REQUEST is queued as the next chat line), `/skill load`
  and trigger matches (`autoLoadSkill`) go the same way, and a leftover `scripts/compiled.*` is ignored. Removed:
  `skill_compile.go`, `DispatchSkill`, `runCompiledScript`, the `HARVEY_*` script environment and its filter, `IsStale`,
  `CompiledBashPath`/`CompiledPS1Path`, `/skill run`, the stale warning, the `scripts/` directory the suggestor made. Docs and
  help text rewritten (`SKILLS.md`, `ARCHITECTURE.md`, `SECURITY.md`, `harvey-skills.7.md`, `harvey.1.md`). Design brief:
  `agents/projects/harvey/design/skills-without-compiled-scripts-design.md`; workspace DR-0008. Original item: **Stop
  supporting skills compiled to Bash/PowerShell; use skills per the skills spec.** Decided 2026-10-23; the workspace stopped
  compiling skills and removed the scripts and the `compile-skill` skill, and the slash command that ran the script was to
  become the skill used directly.
  Still open: compare `ScanSkills` with the current skills specification (brief Q5); a model-driven way to load a skill
  (tool) is a later item; `ActionSkillRun` in the audit log is unused; `harvey-skills.7.html` and `TODO.html` are not regenerated.

- [x] **DONE 2026-10-10 (`cmd/harvey/completion.go`, tests in `completion_test.go`, red first).** `harvey completion bash|powershell [-install|--install]`; the verb list is checked against the switch in `main.go`, every value flag is classified as path or free text, help topics come from the topic index, and the scripts were run (bash through `compgen`, PowerShell through `TabExpansion2`). Exit codes: unsupported or missing shell and surplus arguments 2, a file harvey did not write 73, a failed write 74/77. Original item: **Shell completion with an install option, as in antenna.** `harvey completion bash|powershell [-install]`,
  following `antennaApp/completion.go` (shipped 2026-10-05; `InstallCompletion` is the install half).
  This is the *shell* completion for the `harvey` binary's own verbs and flags (`init`, `help`, `-h`, ...
  in `cmd/harvey/main.go`). It is separate from the in-REPL `/command` tab completion in
  `design/tab-completion-design.md`. Harvey follows the exit-code convention, so a bad shell name is 2
  and a failed install write is 73/74. Document it and add a test that keeps the verb list in step with
  `main.go`. Tests first. Same behaviour as antenna: bash goes to the bash-completion user directory and
  never overwrites a file harvey did not write; PowerShell writes beside the profile and adds one
  dot-source line, once.



- [x] **SUPERSEDED 2026-09-28 (harvey DR-0007): not implemented.** This item's own reason for buffering to JSONL — that classifying a scene EXT (LLM-triggered shell) vs INT (REPL-contained) needs a look at the whole session — stopped holding up once picked up: `RecordExteriorTurn` (`recorder.go`) already ships `EXT.` for a different, existing meaning (remote-endpoint routing), and the LLM-triggered-vs-REPL-typed distinction this item wanted is already expressed live, per call, with no buffering: `RecordShellCommand` (the REPL `!` path) emits `INT. SHELL`; LLM-triggered actions emit `INT. AGENT MODE` via `StartAgentScene`/`RecordAgentAction`. See `harvey:DR-0007` for the full reasoning, including the other reasons (crash-safety, decoupling from Fountain) considered and declined.

- [x] **DONE, shipped in v0.0.16.** Fully integrate the updates to the knowledge model, Harvey should support a learning mode that integrates both human, model and hybrid dialogs for evaluation, summarization, concept tagging and re-ingest for the knowledge base.
- [x] **DONE, shipped in v0.0.16.** I've evolved the development methodology since last working on Harvey. The knowledge took kb has been updated to reflect those changes. Harvey repo needs to be brought into alignment with the new practrices around design decision reviews and recording them in a decisions directory that kb can be used to update the agents knowledge base for the active workspace. This could impact how we treat the knowledge base as a memory reservoir for Harvey, it could also shed light of how we handle boundries between memory layers, documents versus querying SQLite3 database representations, TAGS and the workspace knowledge base

  **Status 2026-09-24 (end of day):** both items above are done and scheduled for **v0.0.16**, per `knowledge-learning-mode-design.md` / `-plan.md`. H0-H7 are done and committed: `/kb learn ingest|draft|review|concepts`, `learn_model` in `harvey.yaml`, `go.mod` at knowledge `fd588ef` (unreleased v0.0.13; RSDOIEL chose to ship on it). Harvey `decisions/`: DR-0001 and DR-0002 accepted, DR-0003 (keep termlib) proposed. The termlib gate is cleared and `harvey/CLAUDE.md` is fixed. What remains before the tag is the release process itself (below), which is RSDOIEL's step.

- [x] **FIXED 2026-09-24. `promptAction` treated end of input as "yes".** Found while building `/kb learn concepts`: Ctrl-D or a closed pipe at a "Write: PATH" box wrote the file. `promptAction` now returns `(choice, ended)` and every caller treats `ended` as quit (`/kb learn concepts`, and both write prompts in `autoExecuteReply`); a bare Enter is still yes. The same pass found that the tagged-block path in `autoExecuteReply` never checked `CheckWritePermission` (only the untagged fallback did), so a read-only path could be written after a yes; it is now refused before the prompt. 8 red-first tests in `commands_test.go`; one older test had encoded the bug ("Empty input → Enter → yes") and now sends a real Enter.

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

- [x] **DONE 2026-10-07 (DR-0030 step 4).** `/model list` and the pickers show the catalog as `not pulled`; `/model pull [--yes] NAME` pulls from it. Ollama pulls stay with the ollama CLI (DR-0022). Original item: **Show and pull the Hailo catalog from `/model`.** hailo-ollama lists the
  models the HAT can run at `GET /hailo/v1/list` and pulls them with
  `POST /api/pull` (Ollama-style progress stream). Harvey only reads
  `/api/tags`, so a model that is not yet pulled cannot be seen or fetched
  from inside harvey (kb observation 369). Detect a hailo-ollama server (for
  example by `/hailo/v1/list` answering), show unpulled catalog entries in
  `/model list` and the picker marked as such, and decide whether
  `/model pull NAME` belongs in harvey for both Ollama and hailo-ollama.

- [ ] **Per-model prompt-size limits.** Measured 2026-10-07 (kb 377): the cap is
  on the WHOLE prompt (system + history + new message), not the system prompt;
  llama3.2:3b on hailo-ollama passes at 3,000 characters and fails at 3,300 with
  HTTP 500 "read failed". Harvey's own prompt is 6,249. Three layers, in order:
  - [x] **Layer 1, 2026-10-07.** `ModelCapability.MaxPromptTokens` in the model
    cache (chars/4 units, 0 = unknown), seeded at 700 for hailo llama3.2,
    kept across re-probes, set with `/model limit`. Startup warns (exit 65 when
    unattended) and each turn is refused before sending. Tests:
    `prompt_limit_test.go`.
  - [x] **Layer 2, 2026-10-07.** The system prompt shrinks to 60% of the limit,
    least essential layer first: the skills catalog, then the tail of HARVEY.md
    (cut at a paragraph break and marked), then a compact preamble, then all of
    HARVEY.md (`prompt_fit.go`). `refreshSystemPrompt` runs at startup and every
    turn, so any model switch is covered, and `/clear` and the plan/pipeline
    commands use the same fitted text. Before each send, `trimHistoryToBudget`
    drops the oldest whole turns (never the latest, the system message or pinned
    context). Both print what they cut. Tests: `prompt_fit_test.go`. Side effect:
    `/clear` now expands HARVEY.md's dynamic sections as startup does; it used to
    re-inject them unexpanded.
  - [x] **Layer 3, 2026-10-07.** A turn that fails like an oversize prompt (a cut
    stream, a context-length error, a provider HTTP 500; not a refused connection
    or a missing model) and whose prompt is at least 200 tokens is retried on
    smaller copies of the conversation, at 70%, 45% and 25% of the failed size
    (`retryWithSmallerPrompt`, `prompt_fit.go`). The first success replaces the
    history with the smaller copy and records its size as the model's limit; if
    none succeeds nothing changes and the original error is shown. Failures on
    hailo-ollama are fast and only a success is slow, which is why a ladder is
    affordable. Not done: the tool-loop path (`RunToolLoop`) does not retry.
    Tests: `prompt_learn_test.go`. The tests caught a panic: a successful retry
    swaps in a shorter history, so `histLenBeforeChat` had to be re-captured.
  Related: a client that abandons a request wedges hailo-ollama until it is
  restarted (kb 378); a request that outlasts `ollama.timeout` does this.

- [x] **DONE 2026-10-08 (RAG, a profile memory save and `/memory mine` verified).** `ollama.url` is now `:11434`, `hailo.url` is `:8000`, `nomic-embed-text` is pulled; a scratch `/rag new`, `/rag ingest` and `/rag query` embedded through Ollama while chat stayed on `hailo`; `/memory profile update` stored a 768-dim embedding. `/memory mine` verified on Ollama (mined, saved, embedded); see the miner fix below. Original item: **Embeddings on harvey.local.** hailo-ollama has no `/api/embed` and none
  of the curated models embeds, so RAG and memory saves fail against it. Install
  regular Ollama on `:11434` alongside, pull `nomic-embed-text`, and confirm
  that RAG stores and the memory store can embed through it while chat goes to
  the HAT. Today `NewEmbedderForEntry` is handed `cfg.Ollama.URL`, so this may
  need a separate embedder URL in `harvey.yaml` (as `EmbedderURL` already
  exists for encoderfile).

- [ ] **Support the standard `-help`, `-version` and `-license` options, as in the author's other Go
  programs (`kb`, `fountain`, `fdx`, `osf`, `scripttool`).** `cmd/harvey/main.go` takes `-h`, `-help` and
  `--help`, but for the other two only `-v`/`--version` and `-l`/`--license`: `-version` and `-license`
  (single dash, long name) are rejected as `Unknown flag`. Accept `-help`, `--help`, `-version`,
  `--version`, `-license` and `--license`, keep the short forms working, and make `harvey help`,
  `harvey.1.md`, the help text and `completion.go` (`completionImmediateOptions`) list the same names.
  Test first (DR-0007): drive the real `run` entry with each spelling and expect exit 0 and the
  version/licence text; then check the exit codes against DR-0003. Also check `cmd/assay` for the same
  options. Added 2026-10-20 at the author's request.

## Update next

- [x] **Blocked on `knowledge`** — **resolved 2026-09-15.** Decided
  2026-09-08 (see `agents/knowledge.db`, project `harvey`, observation id
  398) to hold the release until `kb ingest`'s bugs and `[[wikilink]]`
  tagging settled. Both shipped in `knowledge` v0.0.4–v0.0.6
  (`wikilink-tagging`, `concept-tag-retrieval`, `narrative-documents` — see
  `../knowledge/CHANGES.md`), and `go.mod` had no local `replace` for
  `knowledge` by the time this was checked — it was already a plain tagged
  dependency. Bumped `go.mod` `github.com/rsdoiel/knowledge` v0.0.3 → v0.0.6;
  `go build`/`go test ./...` clean. Also rewired `memory_unified.go`'s
  `recallKB` to try `kb.MatchConceptNames`/`RecallByConceptNames` first
  (concept-tag match, not project-scoped, widened to `records` and
  `reviewed`-status `document` sections), falling back to the original
  project-scoped substring scan over `observations` when no concept matches
  — item 1–2 of `knowledge-learning-mode-feature-request.md`. TDD: 6 new
  tests in `memory_unified_test.go`, confirmed red before implementation.
  **Still open:** items 3–6 of that feature-request doc (the learning-mode
  UX itself, session-to-document ingestion, decisions-directory
  realignment) — untouched by this change.

  **Update 2026-09-17:** re-bumped `go.mod` `github.com/rsdoiel/knowledge`
  v0.0.6 → v0.0.9 (`v0.0.7` ingest/search bug fixes, `v0.0.8` `index --check`
  + `observation update` correction path, `v0.0.9` `project rename`/
  `concept rename` + cross-machine last-writer-wins + `kb index --all` — see
  `../knowledge/CHANGES.md`). `go build ./...` and `go test ./...` clean, no
  API changes touched harvey's four consumers (`harvey.go`,
  `commands_kb.go`, `memory_unified.go`, `terminal.go`); `knowledge.go`/
  `knowledge_merge.go` no longer exist in harvey (fully extracted into the
  module already). `go test -race ./...` could not run on this machine
  (Pi: "ThreadSanitizer: unsupported VMA range, Found 47 - Supported 48") —
  a platform limitation, not something this bump caused; unverified under
  the race detector until run on hardware ThreadSanitizer supports. Items
  3–6 of the feature-request doc remain open and untouched.

  **Update 2026-09-23:** re-bumped v0.0.9 → v0.0.11 (`v0.0.10` `concept
  suggest`/`document tag`/density-linking/`project rename` for record-owning
  projects; `v0.0.11` `document fuzzy-tag`/`frontmatter`, fuzzy clustering,
  `kb search` punctuation fix). `go build`, `go vet`, `go test ./...` clean,
  no code changes needed; race detector still unrunnable on this Pi. Items
  3–6 are now designed: see `knowledge-learning-mode-design.md` /
  `-plan.md` and `decisions/0001`–`0002` (all `proposed`). Track B of that
  plan is gated on `knowledge` v0.0.12 (`../knowledge/library-lift-plan.md`).

- [x] **DONE 2026-09-24: evaluated the `github.com/rsdoiel/termlib` dependency; decision is to keep it for v0.0.16.** Requested 2026-09-15 after the stale `go.mod` `replace` was found. Full facts and options in `termlib-evaluation.md` (Harvey's whole use is 6 lines in `terminal.go`; termlib is the author's own small module with one dependency; Charm would add about 30 packages and a rebuild of the line editor). RSDOIEL chose "keep termlib"; recorded as `decisions/0003-*.md` (accepted). `repl-charm-migration-design.md` had wrongly said the drop was already decided; corrected there. **Update 2026-09-29:** termlib `v0.0.10` (which carries `354195d`, a wide/multi-row prompt fix that does not affect Harvey's one-row prompt) is tagged and `go.mod` requires it. Charm stays a later, separate effort.

- [x] Release readiness — **v0.0.16 is tagged and published (checked 2026-09-25); the tag is left as is and later fixes go forward into the next release. `go.mod` now pins knowledge v0.0.13. The note below is history.** Original: **prep done 2026-09-15, tagging/publishing still
  open, now also gated on the termlib evaluation above.** All three prep
  items from the original note are done: (1) stale
  `replace github.com/rsdoiel/termlib => ../termlib` removed from `go.mod`
  — `go mod tidy` confirmed the build against the real tagged `v0.0.9`, no
  local checkout needed; (2) version bumped `0.0.15a` → `0.0.16`; (3)
  `releaseNotes` written covering everything since `v0.0.15` and propagated
  to `CHANGES.md`/`about.md`/`CITATION.cff`/`version.go` via `cmt`. **Note:**
  `cmt codemeta.json README.md` was run but reverted — it discards
  hand-curated content (Security Note, Features, Quick Start, Documentation
  index) that root `CLAUDE.md`'s "regenerated, never hand-edited"
  categorization doesn't account for; `README.md` was hand-patched instead
  (version/date/notes only). If `cmt codemeta.json README.md` is ever run
  again, diff it before committing — same class of gotcha as the `knowledge`
  repo's Makefile (see root `CLAUDE.md`'s "Note for knowledge"). **Update 2026-09-24:** the termlib gate is cleared (above); release notes now cover the learning mode, the write-prompt and permission fixes and the `/kb search` hyphen fix (hand-patched in `codemeta.json`, `CHANGES.md`, `about.md`, `README.md`; `cmt` was not run). RSDOIEL chose to ship on the knowledge pre-release commit `fd588ef` (v0.0.13 is not tagged), so `go.mod` requires a pseudo-version and the notes say so. **Still
  open:** the actual release process
  (`make release` to cross-compile `dist/*.zip`, then `release.bash` to tag
  `v0.0.16`, push, and create the draft GitHub release) — deliberately not
  run automatically since it pushes commits and creates a public (draft)
  release.

- [x] Cross-machine `knowledge.db` sync — **DONE 2026-07-27**. Steps 1 (UUID migration) and 2 (merge tool) were
  already built; this session applied both, fixed two real bugs discovered along the way
  (`concepts.created_at`, `experiments`→`projects`), and completed a genuine merge, placed on both machines.
  Sequence: pulled both `~/Laboratory` and `~/Laboratory/harvey` up to date on `macmini-rd.local` over SSH (no
  conflicts — checked incoming commits against macmini's one unpushed local commit first); backed up and
  migrated macmini's real live `agents/knowledge.db` (both fixes, verified identical to the earlier copy-based
  test); `scp`'d it to wren; ran `bin/kbmerge -a <wren> -b <macmini> -force` locally; independently verified the
  merged output (`PRAGMA integrity_check` clean, zero dangling join rows, all UUIDs present) before placing it
  anywhere; backed up wren's pre-merge live db; replaced wren's live `agents/knowledge.db` with the merged file;
  `scp`'d that same file to replace macmini's. Confirmed byte-identical (checksum) on both machines afterward.
  Result: 5 projects (`harvey`/`henry`/`antennaApp`/`sparqlset`/`audiobox`), 46 concepts, 181 observations, no
  data lost. See the 2026-07-27 "Cross-machine `knowledge.db` merge completed" entry in `DECISIONS.md`.
  Backups on both machines: `.pre-cleanup-20260727`, `.pre-experiments-migration-20260727` (macmini),
  `.pre-merge-20260727` (wren). **Not done:** macmini's root `Laboratory` repo has an unpushed merge commit
  (`e418c8e`) from the `git pull` step — ask before pushing. **Next, if wanted:** knowledge-base module
  extraction (own repo/`go.mod`, step 3) and JSON-L export (deferred, step 4) — full sequencing in
  `../knowledge_db_merge_design.md`. Full resume context also recorded as a `note` observation in
  `agents/knowledge.db` (project `harvey`, concept `cross-machine-sync`, most recent entry).

## Bugs

- [x] macmini-rd.local's `agents/knowledge.db` was still on the pre-`harvey` `experiments`/`experiment_id` schema
  (documented historically in root `CLAUDE.md`, predating `harvey/knowledge.go`, which has used `projects`/
  `project_id` since its first commit) — 93 real observations and 35 concepts across 4 real projects were
  invisible to the app, and `observations` had no `project_id` column at all. **Fixed 2026-07-27:**
  `migrateExperimentsToProjects` in `knowledge.go`, called from `OpenKnowledgeBase`; no-op if no legacy
  `experiments` table exists (confirmed true for every other reachable `knowledge.db`). See
  `experiments-migration-design.md`/`-plan.md` and `DECISIONS.md` same date. TDD: five new tests in
  `knowledge_test.go`, three confirmed red before implementation. Verified against the real copy of macmini's
  database and via a full successful `bin/kbmerge` run. **Still open:** apply to macmini's actual live database
  (only the copy was migrated/tested).

- [x] `concepts` table missing `created_at` on any `knowledge.db` created before that column was added to the
  base schema DDL (found on macmini-rd.local's real database 2026-07-27, via a genuine cross-machine
  `bin/kbmerge` attempt — `kbAlterStmts` had no `ALTER` for it, unlike every other column added after the
  original `CREATE TABLE`). **Fixed 2026-07-27:** added the missing `ALTER TABLE concepts ADD COLUMN created_at
  DATETIME` (no `DEFAULT CURRENT_TIMESTAMP` — SQLite rejects a non-constant `ADD COLUMN` default on any
  non-empty table, confirmed against real `sqlite3`, not just the Go driver) plus an idempotent one-time
  `UPDATE ... WHERE created_at IS NULL` backfill. TDD: `TestOpenKnowledgeBase_BackfillsLegacyConceptsCreatedAt`
  (`knowledge_test.go`) reproduces macmini's exact legacy shape. See `DECISIONS.md` same date. **Still open:**
  macmini's actual live `agents/knowledge.db` needs this fix applied via its own `git pull` + reopen — only a
  copy was fixed/tested here.

- [x] 24 of 101 `observation_concepts` rows in `agents/knowledge.db` (this machine) reference `observation_id`
  values that no longer exist in `observations` — dangling links, found 2026-07-26 while manually verifying the
  merge tool (see `DECISIONS.md`, same date, "Cross-machine `knowledge.db` merge tool" entry). Likely a historical
  delete that ran on a connection without `PRAGMA foreign_keys=ON` active (SQLite enforces FKs per-connection, not
  persistently in the file) — e.g. a raw `sqlite3` CLI session, since `OpenKnowledgeBase` itself pins a single
  connection (`db.SetMaxOpenConns(1)`) and sets the pragma on every open, so the current Go code path was never
  the source. Not caused by, and didn't affect the correctness of, the UUID migration or merge tool —
  `MergeKnowledgeBases`'s join-based copy already excludes unresolvable links rather than propagating them.
  **Fixed 2026-07-27 (on `wren`):** backed up the live file to
  `agents/knowledge.db.pre-cleanup-20260727`, then ran `DELETE FROM observation_concepts WHERE observation_id NOT
  IN (SELECT id FROM observations)` — removed exactly 24 rows. Also checked the other five parent/join
  combinations (`observation_concepts`→`concepts`, `project_concepts`→`projects`/`concepts`,
  `observation_sources`→`observations`/`sources`) — all were already clean, so no further cleanup was needed.
  This machine's `agents/knowledge.db` only; `macmini-rd.local`'s copy was not touched and should be checked
  separately.

- [x] Remove the prompt to remove previous session at startup (we have a `-resume` and `/resume` option if needed) —
  already fixed in commit `9e3e13b` (2026-07-12, bundled into an earlier "Quick Save" commit, not checked off at
  the time). `pickSession`'s interactive "Resume a prior session? [y/N]" prompt was removed from `Run()`
  (`terminal.go`); `--continue`/`--resume` CLI flags (`cmd/harvey/main.go`) and `/resume`, `/session
  use|continue|replay` (`commands.go`) are the confirmed, working replacement.

- [x] I have both Llamafile and gguf models in ~/Models on my Mac, bit the gguf models are not listed as an option
  (llama.cpp is installed) — fixed 2026-07-13. Root cause: `pickBackend` (`backend_startup.go`), the combined
  startup picker used whenever any llamafile is registered, built its options list from registered llamafiles +
  disk-scanned unregistered llamafiles + live Ollama models — with no code path for `.gguf`/llama.cpp models at
  all. `/model list`/`/model use` (`aggregateModels`) already handled all three backends correctly; the startup
  flow had never been brought in line with that later unification. Fixed by adding a disk-scan branch (mirroring
  the existing llamafile one) plus a `"llamacpp"` option kind that starts the model via the already-existing
  `startLlamaCppModelPath`. See DECISIONS.md 2026-07-13 entry. Test: `TestPickBackend_ListsGGUFModels`.

- [x] Chunk prompt never triggered for Gemma4-E4B — root cause found and fixed
  2026-07-05, see [DECISIONS.md](DECISIONS.md) (2026-07-05 — Chunking guard fix).
  Two bugs: `remainingContext()` returning 0 for "unknown limit" was treated the
  same as "skip the guard" in `builtin_tools.go`'s `read_file` (now falls back
  to a 4096-token budget, matching `file_inject.go`); and `adoptExternalServer`
  never probed context length for llamafile models adopted from an
  already-running server, so `effectiveContextLimit()` stayed 0 for the whole
  session. Tests: `TestReadFile_ChunkingEnabledContextLimitUnknown`,
  `TestAdoptExternalServer_probesContextLength`.

- [x] Llamafile GPULayers defaulted to 99 (maximise GPU) on every platform,
  including Raspberry Pi hardware with no usable GPU-compute backend. This is
  the actual explanation for the `bonsai-8b` (Q1_0) retest below appearing to
  hang for 20+ minutes — the underlying `llama-server` process was still
  running after 2+ hours of CPU time. Fixed 2026-07-05: default changed to 0
  (CPU-only), matching `LlamaCppConfig.GPULayers`'s existing default. See
  DECISIONS.md 2026-07-05 entry. Tests:
  `TestDefaultConfig_LlamafileGPULayersDefaultsToZero`,
  `TestSaveLlamafileConfig_DoesNotPersistDefaultGPULayers`,
  `TestSaveLlamafileConfig_PersistsCustomGPULayers`.

- [x] Chunk-quality retest against the actual Gemma4-E4B model — RESOLVED
  2026-07-05. Downloaded `gemma-4-E4B-it-Q5_K_M.llamafile` (7.4GB) from
  huggingface.co/mozilla-ai/llamafile_0.10 (no longer dependent on the
  `henry` build pipeline). Ran `/read-chunks natural_language_programming.md
  --chunk-size 800 --max-chunks 20 [topic-drift instruction]` — 23 chunks,
  stopped after 4 completed (user time constraints). All 4 chunks were
  coherent, on-topic, and did genuinely useful paragraph-level drift
  analysis — a stark contrast to the original garbled-token bug report.
  **Conclusion: the map-reduce chunking approach itself is sound.** The
  original hallucination was entirely explained by the chunk-prompt guard
  never firing (TODO items above), not model coherence collapse under the
  chunking prompt. Per-chunk pace: ~10 min/chunk at 800-byte chunks,
  CPU-only (`-ngl 0`, confirmed via `ps`), 377–385% CPU utilization — genuinely
  computing, not hung. 23 chunks would extrapolate to ~4 hours total,
  consistent with an overnight/unattended run being the intended use case.
  Full per-chunk output is preserved in
  `agents/sessions/harvey-session-20260705-205110.spmd` (chunks 1-4) even
  though the run was killed before synthesis.

- [x] Benchmark per-chunk timing across candidate models, now that GPULayers
  defaults to 0. No other model has been timed with the GPU-layers fix in
  place — the earlier `bonsai-8b` 20+ min "hang" was confounded by the
  GPULayers=99 bug and is not valid timing data. Use `/read-chunks PATH
  --chunk-size 800 --max-chunks 2` (or 3) on the same test document across
  models to get a fast, comparable per-chunk time without committing to a
  full run. Candidates on disk in `~/Models/` as of 2026-07-05:
  `OpenELM-3B-Instruct-Q4_K_M`, `Qwen3.5-4B-Q5_K_S`, `gemma-4-E2B-it-Q5_K_M`
  (smaller Gemma4 sibling, needs `chmod +x`), `Bonsai-8B-Q1_0` (retest —
  previous timing invalid), `Apertus-8B-Instruct-2509`,
  `granite-4.1-8b-source-Q4_K_M`, plus `gemma-4-E4B-it-Q5_K_M` (~10 min/chunk
  baseline from today). Goal: build a real per-model-per-chunk timing table
  to answer "which model fits a given overnight/unattended time budget on a
  Pi 500."

  **Update 2026-08-08:** Started the real per-model run (Claude Code
  session, not manually at the terminal) — a standalone throwaway Go
  program (`chunkbench`, built against this module via a local `go.mod`
  `replace`, not checked in anywhere) that calls `ChunkDocument` +
  `LlamafileBackend.Start`/`NewClient` + `client.Chat` directly per model,
  sequentially, timing 2 chunks each against `natural_language_programming.md`
  (12711 bytes, `--chunk-size 800` → 23 total chunks, confirms the same
  chunking as the 2026-07-05 run). Stopped by user request partway through
  (3 of 7 models attempted) to free up the Pi; resume by rerunning the
  remaining models below. Confirmed via `ps` that the actual server
  invocation carries `-ngl 0 -c 16384` as configured — the GPULayers fix is
  genuinely in effect for this run, unlike every prior timing attempt.

  Results so far (context_length as configured in `harvey.yaml`):
  - `gemma-4-E4B-it-Q5_K_M` (ctx 16384): chunk 1 = 4m40s, chunk 2 = 4m36s
    (avg ~4m38s/chunk). Notably faster than the "~10 min/chunk" figure
    quoted above — that figure was a rough estimate from the real 23-chunk
    run, not a tight back-to-back 2-chunk measurement; treat ~4.5 min/chunk
    as the more reliable number for this model at this chunk size.
  - `gemma-4-E2B-it-Q5_K_M`: **no valid data** — both chunks errored with
    `connection refused`, and the backend reported "server ready in 0s"
    (immediate, suspicious). Root cause: a genuine race in the benchmark
    script, not a Harvey bug — `LlamafileBackend.Start` adopts an
    already-listening server instead of launching a fresh one (by design,
    for the case of an externally-started server), and the script called
    `Stop()` on the previous model then `Start()` on this one with no gap;
    the prior process's SIGINT hadn't yet released port 8080, so Start
    wrongly "adopted" the dying gemma-4-E4B server, which then actually
    exited moments later. **Needs a Detect()-poll-until-down guard between
    Stop() and the next Start()** before re-running E2B or trusting any
    future back-to-back sequential benchmark script — worth fixing in the
    script (not this package) since real interactive `/llamafile use`
    switches are user-paced, not back-to-back-instant.
  - `Qwen3.5-4B-Q5_K_S` (ctx 16384, the exact model/config this TODO item's
    "Update 2026-07-25" entry above wanted re-verified): chunk 1 = **8m21s**
    — nearly 2x `gemma-4-E4B`'s per-chunk time even though both ran at the
    identical `context_length: 16384`. This is a real, moderately
    surprising data point: it means the earlier "large configured context
    inflates CPU-only KV-cache setup cost" theory is **not** the full
    explanation for Qwen's slowness, since 16384 here is already the
    smallest context of any model tested and it's still the slowest —
    something about this specific model/quant is just inherently heavier
    per token on this CPU. Chunk 2 was in progress (interrupted by the
    stop request) — re-run to get a second data point and confirm chunk 1
    wasn't an outlier (e.g. one-time warmup cost).

  **Not yet run:** `Bonsai-8B-Q1_0` (ctx 65536), `OpenELM-3B-Instruct-Q4_K_M`
  (ctx 16384), `granite-4.1-8b-source-Q4_K_M` (ctx 16384),
  `Apertus-8B-Instruct-2509` (ctx 49152) — all still queued, in that order,
  in the `chunkbench` script's model list.

  **Update 2026-08-08 (completed):** Re-ran `chunkbench` (v2, fixed: a
  `waitForPortFree` poll-until-down guard between each model's `Stop()` and
  the next model's `Start()`, closing the race that invalidated
  `gemma-4-E2B`'s first attempt) for the 6 remaining/retry models. All
  completed cleanly; full table below (2 chunks each, `--chunk-size 800`,
  CPU-only `-ngl 0`, confirmed via `ps` on every model this time):

  | model | context | avg/chunk | extrapolated, full 23-chunk doc |
  |---|---|---|---|
  | `Apertus-8B-Instruct-2509` | 49152 | 1m51s | ~42 min |
  | `granite-4.1-8b-source-Q4_K_M` | 16384 | 2m19s | ~53 min |
  | `gemma-4-E2B-it-Q5_K_M` | 16384 | 2m24s | ~55 min |
  | `Bonsai-8B-Q1_0` | 65536 | 3m36s | ~83 min |
  | `gemma-4-E4B-it-Q5_K_M` | 16384 | 4m38s | ~107 min |
  | `OpenELM-3B-Instruct-Q4_K_M` | 16384 | 6m13s | ~143 min |
  | `Qwen3.5-4B-Q5_K_S` | 16384 | 7m51s | ~180 min |

  **Conclusion: parameter count does not predict per-chunk speed on this
  CPU.** The two fastest models (`Apertus`, `granite`) are both 8B-class;
  the smallest model tested (`OpenELM`, 3B) is the second-slowest, beaten
  only by `Qwen3.5-4B`. Quantization scheme/architecture dominates raw
  size for CPU-only inference here. `Qwen3.5-4B-Q5_K_S` is now confirmed
  slowest across three independent chunk measurements (8m21s, 7m0s,
  8m41s — consistently ~7-8.5 min/chunk), at the *smallest* context length
  of any model tested, which rules out "large configured context inflates
  KV-cache cost" as an explanation for its historical slowness; something
  about this specific model/quant is inherently heavier per token here.
  For an overnight/unattended full-document run on this Pi 500,
  `Apertus-8B-Instruct-2509` is the clear best fit (~42 min vs. up to 3
  hours for `Qwen3.5-4B-Q5_K_S`).

  See `agents/knowledge.db` (Laboratory root), project `harvey`, concept
  `chunking`, for the same summary as a finding observation.

- [x] Added `/read-chunks PATH [--chunk-size N] [--max-chunks N] [--overlap
  paragraph|sentence|none] [INSTRUCTION...]` — runs the chunked map-reduce
  pipeline directly, with no overflow-threshold check, and lets chunk-size/
  overlap/max-chunks be swept per-invocation independent of harvey.yaml.
  See DECISIONS.md 2026-07-05 entry. Tests in `read_chunks_cmd_test.go`.

- [x] Known remaining gap: `startAndUseLlamafile` (`backend_startup.go`) adopts
  an already-running server under a detected model name without registering/
  probing a matching `LlamafileEntry` when that name differs from the
  configured active entry — same class of bug as the fixed `adoptExternalServer`
  case, narrower scope. Fixed 2026-07-13: `useLlamafileEntry`'s result is now
  checked, and when no `LlamafileEntry` exists yet for the adopted name, one is
  registered (empty `Path`, matching `adoptExternalServer`'s own precedent —
  the adopted server's actual model file path is unknown) with a probed
  `ContextLength`. See DECISIONS.md 2026-07-13 entry. Test:
  `TestStartAndUseLlamafile_AdoptedDifferentName_RegistersEntry`.

- [x] `/read-chunks` doesn't fail fast when the llamafile backend is
  unreachable (e.g. the server died after cancelling a prior prompt). Found
  2026-07-06 via `agents/logs/harvey-20260706-172458.jsonl`: every chunk in
  the map phase fired its own "connection refused" to `localhost:8080` and
  was recorded as a per-chunk failure (by design — a chunk failure doesn't
  abort the map phase), then the run only actually errored out at the
  synthesis call. On a multi-chunk document this burns through the whole
  file before surfacing what is really a single root-cause problem. Fixed
  2026-07-13: a new `probeClientReachable` helper (`chunk_analyzer.go`)
  dispatches on the client's `ProviderName()` (ollama/llamafile/llamacpp use
  their existing local health probes; cloud providers and test doubles are
  skipped, `checked=false`) and is called once at the top of
  `RunChunkedAnalysis` — fixing all three chunk-analysis call sites
  (`cmdReadChunks`, `injectOrChunk`, `read_file`'s guard) through their
  existing error-handling paths, no per-call-site change needed. See
  DECISIONS.md 2026-07-13 entry. Test:
  `TestRunChunkedAnalysis_FailsFastWhenBackendUnreachable`.

- [x] Debug log records each chunk's LLM call twice during `/read-chunks` — fixed 2026-07-13.
  Root cause confirmed as described: `RunChunkedAnalysis` (`chunk_analyzer.go`) logged every chunk/synthesis call
  itself while `AnyLLMClient.chatInternal` (`anyllm_client.go`) already logs the same call internally. Fix was not
  a simple "drop the caller-side calls," though: `chatInternal`'s own `DebugLog` field is nil for any freshly-
  constructed client (`resolveDispatchTarget`'s route-registry and local-switch branches both build fresh
  `*AnyLLMClient`s that were never wired), so naively removing the caller-side logging would have silently dropped
  logging entirely for `@mention`-dispatched chunk analysis instead of fixing a duplicate. Fixed in two parts:
  (1) `resolveDispatchTarget` (`dispatch_target.go`) now wires `DebugLog` onto whatever client it resolves, for
  all three of its branches; (2) the now-redundant `dbg *DebugLog` parameter was removed entirely from
  `RunChunkedAnalysis`, along with all its internal logging calls. See DECISIONS.md 2026-07-13 entry. Tests:
  `TestResolveDispatchTarget_RouteEndpoint_WiresDebugLog`, `TestResolveDispatchTarget_LocalSwitch_WiresDebugLog`.
  **Related finding, fixed separately 2026-07-13:** `builtin_tools.go`'s `read_file` pre-read chunking guard had
  the same cosmetic-only `@mention` bug already fixed elsewhere for `/read-chunks`/`injectOrChunk` during Direction
  D (Bug 1 in `subagent-dispatch-design.md`) — it parsed `@mention` to relabel `ChunkAnalysisParams.Model` but
  always dispatched via `a.Client`, never the mentioned model. Missed during that earlier work (only two of the
  three chunk-analysis call sites were found at the time); now fixed the same way, via `resolveDispatchTarget`.
  See DECISIONS.md 2026-07-13 entry. Test: `TestReadFile_MentionDispatchesToNamedModel`.

- [x] `Qwen3.5-4B-Q5_K_S`'s `/read-chunks` chunk 1 ran 54+ minutes (interrupted
  by user 2026-07-06, still pegged at ~389% CPU when stopped — genuinely
  computing, not hung) versus the ~10 min/chunk baseline already measured for
  `gemma-4-E4B-it-Q5_K_M`. Original theory: this entry's `harvey.yaml`
  `context_length` was 180224 at the time, vs. 16384–65536 for the other
  registered models — a much larger configured context can inflate CPU-only
  KV-cache setup/compute cost regardless of actual chunk size.

  **Update 2026-07-25:** confirmed via `gguf-dump` against the GGUF embedded
  in `Qwen3.5-4B-Q5_K_S.llamafile` (extracted with `unzip`, since llamafile is
  a zip-appended APE binary, not a raw GGUF) that the model's own *trained*
  context length is `qwen35.context_length = 262144` — even larger than the
  180224 this item suspected, and far above the 16384–65536 range of every
  other registered model. This makes the KV-cache-allocation theory more
  plausible, not less: llama.cpp/llamafile allocate KV cache proportional to
  the configured `-c` value at server startup (`ActiveLlamafileContextLength()`
  → `StartLlamafileService`, see `backend_llamafile.go`), independent of
  actual prompt/chunk size, so a `-c` anywhere near this model's native max
  would explain slow, CPU-bound startup cost.

  Also confirmed: `agents/harvey.yaml`'s registered entry for
  `Qwen3.5-4B-Q5_K_S` **already reads `context_length: 16384`** — the exact
  value this item proposed testing. No record exists of when or why it was
  changed (no matching git history in this repo — `git log -p -S 180224`
  returns nothing), so this may already be applied but never re-benchmarked.
  Remaining step: run `/read-chunks PATH --chunk-size 800 --max-chunks 2`
  against the current (16384) config to confirm chunk time now falls in line
  with the ~10 min/chunk baseline, then fold into the per-model timing table
  above. Not run yet — this is a multi-minute, CPU-heavy operation and
  deserves an explicit go-ahead rather than running unattended.

  **Resolved 2026-08-08**, by the completed per-model benchmark above: at
  `context_length: 16384` — the exact config this item wanted verified —
  `Qwen3.5-4B-Q5_K_S` measured 8m21s, 7m0s, and 8m41s per chunk across three
  independent runs (~7-8.5 min/chunk, consistent). This confirms the 16384
  setting already fixed the original 54+ minute outlier, but **not** the
  KV-cache-allocation theory itself: 16384 is the smallest context of any
  model benchmarked, yet `Qwen3.5-4B-Q5_K_S` is still the single slowest
  model tested (nearly 2x the next-slowest, `OpenELM-3B`). The remaining
  slowness is model/quant-specific, not context-length-driven — no further
  action planned here.


## Modernization (2026-11-16)

To match the workspace standard (knowledge and opml are the models; Go 1.27.3 across repositories). Do one repository at a time; run the tests and `make -n release` after each step.

- [x] Makefile: add `check-go-version` (go.mod, codemeta.json and the Go in use agree); `check-release` calls it.
- [x] Drop the armv7l target and 32-bit Pi wording (dropped 2026-10-27).
- [x] publish.bash/publish.ps1: take knowledge's checked versions (a failed pull no longer publishes nothing silently).
- [x] release.bash: differs from fountain's only in two echo lines (harvey's are cleaner), so it is left as is.
- [x] release.ps1: take knowledge's (existing-draft check, checksums).
