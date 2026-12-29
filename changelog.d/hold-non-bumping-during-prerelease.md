## Fixes

- Hold non-bumping fragments in `changelog.d/` during active prerelease cycles instead of generating an unreleased section that publishes a prerelease with no user-facing changes. Promoting the prerelease to the next channel or to stable folds any pending non-bumping fragments into that release and clears them.
- Avoid printing a trailing blank line from `semfrag notes` when all sections in the latest release are excluded from release notes.
