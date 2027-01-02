# Changes

## 0.15.0 - 2027-01-02

- Fix "is known summary --md" splitting cells at pipes and rendering HTML
  tags from cell values
- Fix "is cli output" hanging past the command timeout when the command
  leaves a child process running
- "is cli output combined" no longer fails when the command exits non-zero,
  matching "stdout" and "stderr"
- "is cli output" now fails when the command writes more than 1 MiB
- "is cli output" now runs the command in its own process group, as "is cli
  version" already does, so a command that prompts on the terminal is
  stopped until the timeout
- Control characters other than newline and tab are now removed from printed
  values, tables and errors, so that they can't send escape sequences to the
  terminal; "--json" escapes them instead. Invalid UTF-8 bytes are printed as
  U+FFFD
- "is known summary var" now shows [REDACTED] for variables whose names look
  secret (e.g. containing "token", "key" or "pass"), including with "--json"
  and "--md"; use "--show-secrets" to display them
- Errors from comparisons no longer include the value being compared, which
  may be a secret. "--debug" still prints values
- Fix "is cli version ksh" and "is cli version rbash" returning the whole
  version banner. Comparing ksh versions with operators such as "gte" is
  still not supported

## 0.14.4 - 2026-12-28

- Fix every check exiting 0 when COMP_LINE is set in the environment by
  only running shell completion for real completion requests
- Fix "is user sudoer" reporting success when sudo needs a password but its
  message isn't in English (or comes from sudo-rs); it now decides on sudo's
  exit status
- Fix "is there --all", "--verbose" and "--json" running a binary from the
  current directory when PATH has an empty or relative entry; relative
  paths, including ones passed by name such as "./bin/foo", are now skipped
- Fix "is audio", "is battery" and their "known" variants hanging past the
  command timeout or ignoring Ctrl-C
- Release archives, packages and the checksums file now carry GitHub build
  provenance attestations, and releases are immutable

## 0.14.3 - 2026-09-30

- Fix "is there --all" and "is cli version" hanging when a CLI leaves a
  child process running (e.g. PyInstaller builds such as yt-dlp)
- "is there --all" now looks up versions in parallel, and a path that times
  out gets an empty version instead of failing the whole command
- Clean up CLIs we run on timeout, Ctrl-C or SIGTERM rather than leaving
  them running in the background

## 0.14.2 - 2026-09-30

- Fix a potential hang in "is cli version" when a CLI writes heavily to
  STDERR by draining STDOUT and STDERR concurrently
- Cap CLI version output reads at 64 KiB

## 0.14.1 - 2026-09-08

- Fix "is cli version codex" by parsing "codex-cli X.Y.Z" output

## 0.14.0 - 2026-08-05

- Fix "is cli version claude", which previously captured "Code" instead of
  the version number

## 0.13.0 - 2026-04-23

- Fix shell injection in "is there" via binary names containing shell
  metacharacters
- Fix a panic in "is cli version" when the CLI name contains regex special
  characters
- Fix incorrect exit codes for "ne" comparisons
- Fix zombie process accumulation when "is" is invoked in a tight loop
- Accept only decimal integers in "is battery"
- Surface pipe read errors in the CLI output parser instead of discarding them
- Require age comparison values to be between 1 and 36500

## 0.12.0 - 2026-04-23

- Split XDG_CONFIG_DIRS and XDG_DATA_DIRS into per-line entries in
  "is known var"
- Wrap long values in table output
- Fix "is cli output" for commands with embedded arguments
- Return exit code 1 for "is battery" and "is known battery" with no args

## 0.11.0 - 2025-08-28

- Add "is var [name] true"
- Add "is var [name] false"

## 0.10.0 - 2025-08-28

- Add "is audio"
- Add "is known audio"

## 0.9.0 - 2025-06-27

- Add "is known summary var"
- Add "is known summary var --json"
- Add "is known summary var --md"
- Add "is known summary os --md"

## 0.8.2 - 2025-06-17

- Fix gopls version parsing

## 0.8.1 - 2025-05-30

- Fix a bug where "id" showed up twice in a Linux os info summary

## 0.8.0 - 2025-05-10

- Replace some debugging output via:
    - Add "is known summary battery"
    - Add "is known summary battery --json"
    - Add "is known summary os"
    - Add "is known summary os --json"
- Add "is there [binary-name] --verbose"
- Add "is there [binary-name] --verbose --json"
- Wrap "which -a"
    - Add "is there [binary-name] --all"
    - Add "is there [binary-name] --all --json"

## 0.7.0 - 2025-04-18

- Add "is battery" and "is known battery" subcommands
- Add version parsing for golangci-lint
- Add version parsing for gopls
- Suppress "is user sudoer" error message when "sudo" is not installed

## 0.6.1 - 2025-01-27

- Allow for empty string comparisons via "eq" and "ne" in "is var". e.g.
  - is var FOO eq ""
  - is var FOO ne ""

## 0.6.0 - 2025-01-20

- Add var subcommand
- Add sequoia to macos code names

## 0.5.5 - 2024-10-29

- Add version parsing for hugo

## 0.5.4 - 2024-08-16

- Run "command -v" via "sh -c" (GH#37) (Olaf Alders)

## 0.5.3 - 2024-06-22

- Parse versions for: dig, perldoc, fpp, fzf, screen, sqlite3 and typos (GH#35)
  (Olaf Alders)
- Improve completion documentation

## 0.5.2 - 2024-06-18

- Add some simple command line completion (GH#20) (Olaf Alders)

## 0.5.1 - 2024-06-18

- Add NetBSD and FreeBSD to build targets (GH#33) (Jason A. Crome)

## 0.5.0 - 2024-06-08

- Add fso subcommand (GH#32) (Olaf Alders)
- Fix neovim nightly version parsing (GH#28)

## 0.4.3 - 2024-03-05

- Add OCaml toolchain (GH#27) (Rawley)

## 0.4.2 - 2023-11-27

- Fix cli version parsing for "rustc"
- Add "sonoma" to macOS codenames

## 0.4.1 - 2023-09-28

- Ensure stringy comparison of "in" via optimistic compare

## 0.4.0 - 2023-09-27

- Add "in" for matching on items in a comma-delimited list

## 0.3.0 - 2023-09-24

- Add --major, --minor and --patch version segment constraints

## 0.2.0 - 2023-09-15

- Add "is command output"

## 0.1.2 - 2023-09-08

- Improve docs
- Re-organize internals

## 0.1.1 - 2023-08-16

- Add better fallback version parsing
- Add "is user sudoer"

## 0.1.0 - 2023-07-05

- Add h|hour|hours to cli age units

## 0.0.9 - 2023-07-04

- Add "cli age"

## 0.0.8 - 2023-06-23

- Parse openssl versions
- Add a linux release for arm 7

## 0.0.7 - 2023-06-15

- Remove "os arch" which was badly named and not necessarily correct

## 0.0.6 - 2023-06-14

- "command-version" is now "cli version"
- Add more os attributes and attribute comparisons

## 0.0.5 - 2023-05-29

- Silence error output when a command is not found

## 0.0.4 - 2023-05-26

- Add a --version flag

## 0.0.3 - 2023-05-20

- Tweak goreleaser config

## 0.0.2 - 2023-05-20

- Test goreleaser GitHub action

## 0.0.1 - 2023-05-20

- First release upon an unsuspecting world.
