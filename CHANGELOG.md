# 0.12.2 - December 29th, 2026

## Fixes

- Merge all pending prereleases since the last stable release during `promote stable`, including earlier prereleases superseded by a higher version bump (for example, `9.2.5-beta.1` followed by `9.3.0-beta.1` promoting to `9.3.0`).
- Reject `promote` when an `UNRELEASED` section appears below the top of the changelog, matching `generate`.
- Reject stable promotion when a pending prerelease targets a higher version than the top changelog section, instead of releasing with incomplete notes.

# 0.12.1 - December 29th, 2026

## Fixes

- Clarify in the CLI help and README when promotion folds pending non-bumping fragments into an existing prerelease instead of requiring `generate` first.
- Hold non-bumping fragments in `changelog.d/` during active prerelease cycles instead of generating an unreleased section that publishes a prerelease with no user-facing changes. Promoting the prerelease to the next channel or to stable folds any pending non-bumping fragments into that release and clears them.
- Avoid printing a trailing blank line from `semfrag notes` when all sections in the latest release are excluded from release notes.
- Preserve historical section headings when promoting releases after a config change, while still validating pending fragments against the current config.
- Leave the changelog unchanged and restore held fragments if promotion cannot clear the fragment queue or write the changelog, so the promotion can be retried.

# 0.12.0 - December 29th, 2026

## Features

- Add an optional `notes` boolean to section config. Set `"notes": false` to keep a section in `CHANGELOG.md` while omitting it from release notes. `semfrag notes` preserves the Markdown formatting of visible sections. Omit `bump` too for changelog-only entries such as chores.

## Fixes

- Merge non-bumping fragments into an already queued unreleased version or an active prerelease. If no release is queued after a stable release, keep the fragments in `changelog.d/` to ship with the next release.

# 0.11.1 - November 3rd, 2026

## Fixes

- `rollback` now undoes the release commit by pushing a revert commit with `[skip ci]` instead of force pushing the branch back. The force push's head commit had no `[skip ci]`, so a release workflow triggered by pushes started again, and a release that kept failing looped forever. Set the revert's message with the new `commit-message` input.

# 0.11.0 - October 9th, 2026

## Features

- Look for `semfrag.json` in the current directory and each parent directory, stopping at the git root or filesystem root.

# 0.10.0 - October 8th, 2026

## Breaking Changes

- Rewrite `semfrag` in Go, replacing the TypeScript/Bun implementation. JavaScript/TypeScript projects can no longer import the programmatic API; the npm package now installs the prebuilt Go binary for your platform with `npm install -g semfrag` instead of shipping JavaScript. The CLI, config file and changelog formats are unchanged.

# 0.9.0 - October 4th, 2026

## Breaking Changes

- Replace the `release` command with `promote <channel>`. It always takes a target channel (`stable`, `alpha`, `beta` or `rc`) and moves prereleases forward along the alpha -> beta -> rc -> stable ladder. The `--alpha`, `--beta`, `--rc` and `--pre` flags and custom prerelease tags are removed.

# 0.8.0 - October 4th, 2026

## Features

- Add composite GitHub Actions for language-agnostic releases: `setup` installs the standalone binary, `prepare` merges fragments and finalizes the release, `publish` commits, tags and creates the GitHub release, `rollback` undoes a failed release (including failures in your own publish steps), and `check` validates fragments on pull requests.

# 0.7.0 - October 3rd, 2026

## Features

- Publish standalone `semfrag` binaries for Linux, macOS and Windows on x64 and arm64 (including musl) with every GitHub release, built via `bun build --compile`. They require no runtime to be installed.

# 0.6.0 - October 3rd, 2026

## Breaking Changes

- Change the default section order to `Breaking Changes`, `Features`, `Fixes`, so features are listed before fixes.

# 0.5.0 - October 3rd, 2026

## Features

- Stamp the release date next to the version when running `release`, e.g. `1.1.0 - January 1st, 2026`.

# 0.4.0

## Breaking Changes

- Rename the package and CLI from `changelog-d` to `semfrag`. The default config file is now `semfrag.json` and the `changelog-d` binary is now `semfrag`.

# 0.3.0

## Features

- Add `semfrag notes` to print the changelog body of the latest release, and use it to generate GitHub release notes.

# 0.2.0

## Features

- Add `semfrag latest` to print the most recent released version from the changelog.
- Add a GitHub Actions workflow that releases and tags on every merge to `main`.

# 0.1.0

## Features

- Add `semfrag init` to create an empty changelog with a `1.0.0` or `0.1.0` unreleased heading, a default `semfrag.json`, and the fragments directory.
- Support `0.y.z` versions: the initial version stays fixed until the first release, and a `0.y.z` config makes `Breaking Changes` bump `MINOR`.
