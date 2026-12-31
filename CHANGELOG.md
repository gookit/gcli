# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to semantic-ish versioning.

## [Unreleased]

### Fixed

- **completion**: dynamic completion and the static bash/zsh scripts did not offer options inherited from a parent (`SharedOpts`), and offered hidden commands and hidden options. Shared options are merged before completing, hidden commands are left out of the offered names while their options stay completable, and hidden options are omitted from the static scripts
  ([#198](https://github.com/gookit/gcli/pull/198)).
- **`gflag` struct binding**: an embedded struct tagged `flag:"-"` was expanded before the skip check, so its fields were registered as flags. Fields tagged `flag:"-"` are skipped before anonymous fields are expanded
  ([#197](https://github.com/gookit/gcli/pull/197)).
- **zsh static completion**: a description containing a single quote (`user's info`) ended the zsh
  string early and broke the script. Single quotes are escaped as `'\''` now
  ([#196](https://github.com/gookit/gcli/pull/196)).
- **`gflag` string defaults on a preset field**: binding a string option whose target already held a
  value (`Host: "old"` with `default=127.0.0.1`, or `StrOpt`/`StrOpt2`/`StrVar` with a configured
  default) used the preset value as the flag default and dropped the configured default or ENV
  expansion. The preset value is used only when no default is configured now, and that fallback
  clears the cached default wrapper, matching numeric options
  ([#195](https://github.com/gookit/gcli/pull/195)).
- **`gflag.InheritOptsFrom`**: an inherited option whose full name matched a local short alias (for
  example a parent required `n` and a child option `name` with short `n`) was still registered, so a
  valid local invocation failed the required check. Inherited options whose name is already a local
  short name are skipped now ([#194](https://github.com/gookit/gcli/pull/194)).
- **`gflag` boolean `ValidValue`**: wrapping a boolean flag in `ValidValue` made `--verbose input.txt`
  consume the filename as the flag value and fail validation. `ValidValue` forwards `IsBoolFlag` to
  the wrapped value now, so the filename stays positional
  ([#193](https://github.com/gookit/gcli/pull/193)).
- **`gflag` required options with a collector**: a required duration rejected `--ttl 0ms` but accepted
  the same `0ms` from a collector (and a required int accepted `00`). After `Set`, the required check
  uses the parsed value (`CliOpt.IsEmpty()`) while the collected text is still passed to the
  validator and handler ([#192](https://github.com/gookit/gcli/pull/192)).
- **`gflag` negative number arguments**: the reordering treated `-5` as an option of the flag set
  when it was the first argument (`add -5 3` failed with `option provided but not defined: -5`).
  A `--` is added before the arguments when the first one starts with `-` now, and a token that is
  a registered option with a digit name (`-4` for `--ipv4`) is treated as an option in any position
  ([#191](https://github.com/gookit/gcli/pull/191)).
- **`gflag` float and uint options**: binding an option wiped a value the target already held
  (`Rate: 0.5`, `Port: 8080` became `0` with `FromStruct`, `Float64Opt`, `UintOpt` and
  `Uint64Opt`). When the default is zero the current value is used now, like `intOpt`; a non-zero
  default and a command-line value still win, and a kept value satisfies `required`
  ([#190](https://github.com/gookit/gcli/pull/190)).
- **`gflag` duration option**: a `time.Duration` field tagged `default=5s` ended up as `0s`
  because the default went through the int64 parser, and a field that already held a value was
  overwritten with `0s` when it had no default. A duration string is parsed with
  `time.ParseDuration` first (a bare number is still nanoseconds), and a zero default keeps the
  current value; a kept value satisfies `required`
  ([#189](https://github.com/gookit/gcli/pull/189)).
- **`gcli` dynamic completion**: finding the current command skipped options but not their values,
  so `app --config dev.yml top <TAB>` offered top-level commands instead of the subcommands of
  `top`, and `app top --name sub <TAB>` continued inside `top sub`. The word after an option that
  takes a value is skipped too; `--config=dev.yml` and bool options work as before and completing
  the value itself is unchanged
  ([#188](https://github.com/gookit/gcli/pull/188)).
- **`gcli` static completion (bash)**: `buildForBashShell` skipped a command without options before
  adding its name to the command list, so `app sta<TAB>` never completed `status` while the zsh
  script listed it. The name and aliases are added first now; only the option `case` branch is
  still skipped ([#187](https://github.com/gookit/gcli/pull/187)).
- **`gcli` description backquotes**: `wrapColor2string` matched greedily, so two backquoted spans
  in one description (the words `a` and `b` each in backquotes) became a single colored span from
  the first backquote to the last. Each span is matched on its own now, and a lone backquote is
  left alone
  ([#186](https://github.com/gookit/gcli/pull/186)).
- **`gcli` nested sibling commands**: `AddCommand` copied the parent's `pathNames` slice header
  without limiting its capacity, so from the fourth level on siblings appended into the same
  array and all but the last name were lost (`Path()`, `ID()`, the help usage line and `docgen`
  files were wrong). The capacity is limited before appending, so the first append copies
  ([#185](https://github.com/gookit/gcli/pull/185)).
- **`gflag` duration option**: a zero `time.Duration` option prints as `"0s"`, not `""`, so
  `valIsEmpty` never treated it as empty and a `WithRequired()`/collector duration option left
  unset was not reported (and `IsEmpty()` was false). `FlagTypeDur` now treats `"0s"` as empty,
  like the int `"0"` and float `"0.0"` cases
  ([#184](https://github.com/gookit/gcli/pull/184)).
- **`gflag` pointer options**: the `Bool`, `Int`, `Int64`, `Uint` and `Uint64` helpers registered
  their `defVal` argument instead of the configured default, so `WithDefault()` and a `${ENV}` default
  were ignored on the flag; `Str` and the `*Opt`/`*Var` helpers already used `opt.DValue()`. A default
  that does not fit the target width is `0` now instead of a wrapped value, and a decimal default
  truncates like a float one (`"1.6"` and `float64(1.6)` both give `1`)
  ([#182](https://github.com/gookit/gcli/pull/182)).
- **`gflag` argument handler**: `CliArg.Handler` is the read handler of `GetValue()`, as documented,
  so binding a value does not run it anymore. A handler that converted a string to a slice was
  applied twice: the second run got the slice and `GetValue()` panicked with `interface conversion:
  interface {} is []string, not string`. `Val()`, the typed accessors and `AfterFn` keep working on
  the stored value, and a validator still converts before storage
  ([#181](https://github.com/gookit/gcli/pull/181)).
- **`gcli` completion detection**: the meta-flag scan did not stop at the end-of-options marker, so a
  token after `--` that only looked like a completion request switched an ordinary run into
  completion mode — it skipped the app init hooks and the option parsing of the command. Tokens after
  `--` are operands now ([#180](https://github.com/gookit/gcli/pull/180)).
- **`gflag` float option**: a zero float option was not seen as empty — `valIsEmpty` compared with
  `"0.0"` while `strconv.FormatFloat` writes `"0"`, so a required `Float64Opt` at its default never
  reported `option 'ratio' is required` ([#179](https://github.com/gookit/gcli/pull/179)).

## [v3.8.6] - 2026-10-29

### Added

- **`gflag.StrictFormatArgs`**: the strict mode long option normalization (`--a` => `-a`,
  `---name` => `--name`) is exported from `gflag` now, next to `ExpandShortArgs` and
  `RearrangeArgs`, so it can use the option metadata. `gcli` keeps the mode switch and calls it.

### Fixed

- **`gflag` short-option expansion**: with `EnhanceShort` enabled, the preprocessing split the
  token after a value-taking option before it could be used as that value — `--name -ab` became
  `--name -a` and switched `-b` on — and it also rewrote literal arguments after `--` and the
  options of a later subcommand. The expansion keeps the next token of a known value-taking
  option verbatim now, and stops at `--`, at the subcommand / reorder boundary and at the first
  positional argument when reordering is off. Registered numeric short aliases and bool groups
  keep working, and `EnhanceShort=0` (the default) is unchanged.
- **`gcli` strict mode**: the positional arguments after `--` stay verbatim (`-- --a ---b` no
  longer becomes `-a -b`), and so does the value of a value-taking option, even when it looks
  like an option: `--name --a` keeps `--a` and `-n ---deep` keeps `---deep` (the short alias is
  resolved). A bool option takes no value, so the token after it is still normalized as an
  option; the `EnhanceShort` splitting (`-ab` => `-a -b`, `-Oab` => `-O` + `ab`) and the `--`
  terminator handling are unchanged.

## [v3.8.5] - 2026-10-15

### Changed

- **Terminal-level end-to-end tests now run inside `go test`**, driven by
  [`gookit/gopty`](https://github.com/gookit/gopty)'s `ptytest` fixture.
  `e2e_pty_test.go` runs the built example app (`./_examples/cliapp`) on a real pty —
  unix uses `creack/pty`, Windows uses ConPTY — and covers the cases the old scripts
  covered: an empty answer is asked exactly once and the typed value is used, an
  option given (`--token x`) is not asked, `-h` never asks, a shared (inherited)
  option is asked once at the executing command and the leaf reads the collected
  value, and the cliui `interact` confirm/read prompts. The Python PTY smoke scripts
  (`scripts/ptysmoke`) and the Windows console driver (`scripts/wincons`) they
  replace are gone (~926 lines), so CI needs neither Python nor a console driver;
  `go test ./... -short` skips the terminal cases.
- **Requires Go 1.23 or newer** (the module `go` directive, was 1.22). The test
  dependency `github.com/gookit/gopty` v0.1.1 declares the same floor and keeps
  `golang.org/x/sys` at v0.30.0, so no module in the build list asks for Go 1.24+.
- Bump `github.com/gookit/gopty` to **v0.1.1** (test dependency; it fixes the
  `wincons` references in its docs and adds its own CI).

[v3.8.6]: https://github.com/gookit/gcli/compare/v3.8.5...v3.8.6
[v3.8.5]: https://github.com/gookit/gcli/compare/v3.8.4...v3.8.5

## [v3.8.4] - 2026-10-15

### Changed

- **Duplicate-bind panics now include the command path.** When an option (or
  argument) is bound twice on the same command, the panic message now appends
  `in command '<path>'` (e.g. `redefined option flag 'dry-run' in command 'git
  branch'`), making the offending command easy to locate. The command's flag set
  is now named by its full path (`Command.Path()`); the flag-set name is only used
  for such diagnostics, so help output is unaffected.
- Bump `github.com/gookit/cliui` to **v0.5.3**. v0.5.1 changed
  `interact.Confirm/Unconfirmed/AnswerIsYes` to return `(bool, error)`, which broke
  the `builtin` package build; v0.5.2/v0.5.3 restore the legacy signatures (and add
  `*E` variants), so no code change is needed.

### Fixed

- **Shared (inherited) options keep their metadata and are handled once, at the
  executing command.** `gflag.Parser.InheritOptsFrom` used to copy a subset of the
  option metadata, so an inherited option lost its default value — a `${ENV_VAR}`
  default was rendered as the *resolved* value in help, leaking it (e.g. a token) —
  lost `Hidden` (hidden options showed up in sub-command help) and lost its type
  (reported as `var`, so `TakesValue()` was wrong for bool flags, breaking value
  completion). It now copies the full metadata.
  `Required` / `Validator` / `Collector` / `Question` / `Handler` are stripped from
  the per-command merged copies and handled once by `Command.prepareSharedOpts()`
  when the executing command runs, with the final value (order: collect → required →
  validate → handler). Previously `Collector` / `Question` / `Handler` never ran for
  shared options, while `Validator` ran again per segment — an option given in a
  sub-command segment could be prompted/validated before that segment was parsed.

[v3.8.4]: https://github.com/gookit/gcli/compare/v3.8.3...v3.8.4

## [v3.8.0] - 2026-06-22

### ⚠️ Breaking Changes

- **Per-app parse state moved out of `GlobalOpts` into a new `AppOptions` type.**
  The runtime fields `ShowHelp` / `ShowVersion` / `inCompletion` / `genCompletion`
  are no longer on `GlobalOpts`; each `App` (and standalone command) now owns its
  own `AppOptions`, so concurrent `App` instances no longer share these. `App.Opts()`
  still returns the process-level `*GlobalOpts` (so `app.Opts() == gcli.GOpts()` and
  `app.Opts().Verbose` are unchanged); use the new `App.AppOpts()` for the per-app
  state. Process-level config (`Verbose` / strict / `EnhanceShort` and the logger)
  stays in the package singleton, so log-level behavior is unaffected.

### Added

- **Three-tier option model with shared (inherited) options: `Command.SharedOpts()`**
  (≈ cobra's `PersistentFlags`). Options bound on `c.SharedOpts()` are inherited by
  the command **and all of its descendant commands**, sharing the same bound variable
  (the same `flag.Value`/pointer). This adds a *shared* middle tier between the existing
  *global* (app) and *local* (per-command) options, so a parent option like
  `--git-dir` can be written and parsed in any sub-command segment —
  `app top sub --git-dir /x` and (with arg reorder) `app top sub arg --git-dir /x`
  both work. Use `c.SharedOpts()` with any binder (`BoolOpt/StrOpt/Opt[T]/FromStruct/...`).
  A local option of the same name on a sub-command takes priority; `Required` on a
  shared option is validated at the executing (leaf) command. New gflag primitive
  `Parser.InheritOptsFrom(src, category...)` re-registers another parser's options by
  their underlying `flag.Value`. In a sub-command's help, options inherited from
  ancestors are grouped under an **`Inherited Options`** section (a command's own
  shared options render with its local options).
- **Command documentation generation: new `docgen` package + builtin `GenDoc` command**
  (≈ cobra's `cobra/doc`). `docgen` renders a single command or a whole app to
  **markdown** (`CmdMarkdown` / `AppMarkdown` / `MarkdownTree`) and **man pages (roff)**
  (`CmdMan` / `ManTree`). Add `builtin.GenDoc()` to an app, then run
  `./cliapp gendoc -f md|man -o ./docs` to export docs. Adds a `gflag.CliOpt.TypeName()`
  accessor for the option type name.

### Fixed

- **`FromStruct` now expands anonymous embedded structs of an *unexported type*.**
  The unexported-field-name skip used to run *before* the anonymous-field check, so
  an embedded field whose **type name is lowercase** (e.g. `baseFlags`, `commonOpts`
  — as used by the `struct-flag` demo and the docs) was silently dropped and its
  options were never generated. The anonymous check now runs first; the exported
  inner fields of such an embed are reflectable/addressable and bind correctly. This
  is independent of the tag rule (`TagRuleNamed` / `TagRuleSimple` / `TagRuleField`).

[v3.8.0]: https://github.com/gookit/gcli/compare/v3.7.0...v3.8.0

## [v3.7.0] - 2026-06-22

### Added

- **Struct-tag binding: more field types + `enum`.** `FromStruct` now binds
  native `[]string` / `[]int` / `[]bool` (repeatable, e.g. `--name a --name b`),
  `time.Duration` (e.g. `--ttl 1h30m`), and `map[string]string` (repeatable
  `--meta k=v`) directly — no need to declare the special `gflag.Strings`/`KVString`
  types. A new `enum:"a,b,c"` tag key sets the option's value candidates (for
  completion) and adds membership validation. Internally the struct binder no
  longer uses `unsafe`.
- **Generic option binding: `gflag.Opt[T]` / `gflag.BindVar[T]`.** A type-safe
  generic API that dispatches on the pointer type to the matching binder, so one
  call replaces the per-type `BoolVar/IntVar/StrVar/...`. Supports the same set
  of types as struct binding (scalars, `time.Duration`, slices, `map[string]string`,
  and any `flag.Value`). Example: `gflag.Opt(fs, &name, "name", "n", "tom", "user name")`.

[v3.7.0]: https://github.com/gookit/gcli/compare/v3.6.0...v3.7.0

## [v3.6.0] - 2026-06-21

### ⚠️ Breaking Changes

- **Renamed package `github.com/gookit/gcli/v3/events` → `github.com/gookit/gcli/v3/gevent`.**
  The directory, file, and package name were renamed for naming consistency with
  the other sub-packages (e.g. `gflag`). The old `events` package no longer
  exists; update your imports. The event-name constants themselves are unchanged
  (`OnAppInitAfter`, `OnCmdRunBefore`, ...).

### Added

- **Full event-name aliases on the `gcli` package.** Every event name is now
  exposed as a `gcli.Evt*` constant (1:1 with the `gevent.On*` names), so you can
  reference event names directly from `gcli` **without importing the event
  package**. New aliases: `EvtAppInitBefore`, `EvtAppExit`,
  `EvtAppBindOptsBefore`, `EvtAppBindOptsAfter`, `EvtAppCmdAdd`, `EvtAppCmdAdded`,
  `EvtAppOptsParsed`, `EvtAppHelpBefore`, `EvtAppHelpAfter`, `EvtCmdInitBefore`.
- **Auto-reorder of input args (`Config.DisableReorderArgs`, enabled by default).**
  Before parsing options, the input args are rearranged into the canonical
  `--options... arguments` form, so options written *after* positional arguments
  are still parsed instead of being silently dropped — e.g. `cmd arg --name tom`
  now works the same as `cmd --name tom arg`. A known value-taking option keeps
  its value (`--name tom`); bool options, `--opt=val`, negative-number tokens
  (`-5`), a lone `-`, and everything after `--` are handled correctly. In a
  multi-level app **only the final executed command's args are reordered** —
  reordering stops at a sub-command name, so parent/sub option sets never mix.
  Disable per parser via `gflag.WithReorderArgs(false)` or
  `Config.DisableReorderArgs = true` to restore the strict std-flag order.

### Changed

- Mixed `arguments` + `--options` input on a command no longer loses the options.
  This is a **behavior change** but strictly more permissive: any input that
  parsed before still parses the same; only previously-failing orders now succeed.

### Migration

| Before | After |
|---|---|
| `import "github.com/gookit/gcli/v3/events"` | `import "github.com/gookit/gcli/v3/gevent"` |
| `events.OnAppInitAfter` | `gevent.OnAppInitAfter` — or `gcli.EvtAppInit` (no import needed) |
| `events.OnCmdRunBefore` | `gevent.OnCmdRunBefore` — or `gcli.EvtCmdRunBefore` (no import needed) |

> Tip: prefer the `gcli.Evt*` aliases to drop the event-package import entirely.

[v3.6.0]: https://github.com/gookit/gcli/compare/v3.5.0...v3.6.0

## [v3.5.0] - 2026-06-06

**Highlights:** more flexible struct binding (a new `field` tag rule plus automatic anonymous-field expansion), declarative interactive input via `Question`, and opt-in POSIX short-option merging through `EnhanceShort` — configurable per command or globally with `gcli.SetEnhanceShort()`.

### Added

- **Struct binding: `TagRuleField` tag rule.** A new rule for `FromStruct` that
  uses the **field name** (SnakeCase) as the option name and reads metadata from
  independent tag keys (`flag` for shorts, plus `desc` / `default` / `required`).
  Select it via `c.FromStruct(ptr, gcli.TagRuleField)`.
- **Struct binding: anonymous field expansion.** Anonymous nested structs are now
  expanded automatically, so a shared option set can be embedded and reused.
- **Declarative interactive input: `CliOpt.Question`.** When an option value is
  empty, GCli can collect it via an interactive prompt (a built-in default
  collector). Set it with `gflag.WithQuestion("...")`. A custom `Collector` still
  takes priority over `Question`.
- **POSIX short-option enhancement: `Config.EnhanceShort`.** Opt-in combining of
  short options with self-documenting levels `EnhanceShortNone` (0, default),
  `EnhanceShortMerge` (1, `-aux` => `-a -u -x` when all are bool), and
  `EnhanceShortAttach` (2, also `-Ostdout` => `-O stdout`). A group is split only
  when **all** members are bool short options, so value-taking shorts are never
  mis-parsed.
- **Global `EnhanceShort` setting.** `gcli.SetEnhanceShort(level)` /
  `gcli.EnhanceShort()` apply a level to every command at once; a command's own
  `Config.EnhanceShort` still takes priority.
- **Demo commands** under `_examples/cmd`: `struct-flag` (field tag + anonymous),
  `short-merge` (EnhanceShort), `ask-demo` (Question).

### Changed

- Strict mode now drives the safe `EnhanceShort` path internally instead of the
  old "blind split", which used to mis-split value-taking short options (e.g.
  `-Ostdout`). `strictFormatArgs` is reduced to long-option normalization only.

[v3.5.0]: https://github.com/gookit/gcli/compare/v3.4.1...v3.5.0

## [v3.4.1] - 2026-06-05

### Added

- **Built-in shell completion (no `genac` registration needed).**
  - `--gen-completion <bash|zsh|pwsh>` statically generates a completion script
    and exits.
  - `--in-completion` computes completion candidates at runtime; generated
    scripts are *thin* and delegate to it, so they need no regeneration when
    commands change.
  - PowerShell (pwsh) dynamic completion via `Register-ArgumentCompleter`.
  - A silent completion mode suppresses lifecycle hooks so stdout only contains
    candidates / the script.
- **Option value candidates: `CliOpt.Choices`** (`gflag.WithChoices(...)`) feed
  value completion for an option.
- **Command middleware: `Command.Use(...)`** runs handlers in registration order
  before the command's main `Func`; any handler returning an error aborts the
  chain.
- **Application middleware: `App.Use(...)`** applies before every command.

### Fixed

- `doExecute`'s `recover()` is now a proper `defer`, so panics during command
  execution are actually caught.

[v3.4.1]: https://github.com/gookit/gcli/compare/v3.4.0...v3.4.1

## [v3.4.0] - 2026-06-04

### ⚠️ Breaking Changes

- **Removed public package `github.com/gookit/gcli/v3/helper`.** It has been
  moved to the internal package `internal/helper`. These were internal-only
  utilities (`IsGoodName`, `IsGoodCmdId`, `IsGoodCmdName`, `Panicf`,
  `RenderText`). If you imported it directly, inline your own helpers instead.
- **Removed unused public package `github.com/gookit/gcli/v3/gclicom`** (it was
  a leftover after the show/progress migration to `gookit/cliui` and had no
  in-tree usages).
- **Removed the global `--verbose` / `--verb` option.** It bound to a per-app
  copy that was never read by the logger, so it had no effect. Control the log
  level via the env var `GCLI_VERBOSE` (e.g. `GCLI_VERBOSE=debug`) or
  `gcli.SetVerbose()` / `gcli.SetDebugMode()` in code.

### Added

- **Command grouping in help.** Set `Command.Category` to group commands under
  a titled section in the application help. Uncategorized commands fall back to
  the default `Available Commands` group (output unchanged when no category is
  used).
- **Option grouping in help.** Set `CliOpt.Category` (or use
  `gflag.WithCategory("name")`) to group options under a titled sub-section.
  Uncategorized options render first with no sub-title (backward compatible).

### Fixed

- **`help <command>` now works on first invocation.** Previously it printed
  `unknown input command "help"` because `help` was not treated as a command.
- **`findSimilarCmd` no longer pollutes the command registry.** It used to write
  a phantom `help` entry into the real `cmdNames` map on any unknown-command run.
- **`Command.Copy()` no longer clears the source command's hooks** (the shallow
  copy shared the `*Hooks` pointer and reset the original).
- **`gflag.Parser.Parse` no longer silently swallows panics** — a recovered
  panic is now returned as an error instead of being printed and ignored.
- Fixed a compile error in the `_examples` progress demo after the
  `cliui/progress` `int64` signature change.

### Changed (internal)

- Global options are now a single source of truth: `App` reuses the package-level
  `gOpts`. **NOTE:** multiple `App` instances in the same process now share the
  global options (verbose/help/version/strict/completion).
- `App.findCommandName` is now side-effect free (returns a `foundCmd` instead of
  mutating `app.args` / `app.inputName` mid-parse).
- Merged the duplicated option-validation logic shared by `Parser.Parse` and
  `CliOpts.ParseOpts` into a single `validateAll`.
- Moved internal-only `helper` utilities under `internal/`.

### Migration

| Before | After |
|---|---|
| `import "github.com/gookit/gcli/v3/helper"` | internal now — inline your own helper |
| `import "github.com/gookit/gcli/v3/gclicom"` | removed |
| CLI flag `--verbose 4` | env `GCLI_VERBOSE=debug` or `gcli.SetVerbose(gcli.VerbDebug)` |

[v3.4.0]: https://github.com/gookit/gcli/compare/v3.3.1...v3.4.0

---

## v3.0.1 - 2021-04-23

**new**

- [x] add some special flag type vars
- [x] support hidden command on render help by `c.Hidden=true`

**fixed**

- [x] alias not works on command ID
- [x] render color on command/option/argument description

## v3.0.0 - 2021-04-23

**new**

- [x] support multi level sub commands
- [x] support parse flags from struct tags
- [x] support flag/argument validate
- [ ] support controller on application `app.controllers []Controller`
  - 独立于commands之外的。Independent of commands.
  - 支持组选项，全部子命令都拥有这些选项 `Config/GroupOptions()` 里绑定组选项。
- [x] 支持单个command、controller独立运行
