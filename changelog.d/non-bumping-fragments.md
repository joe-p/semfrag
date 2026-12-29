## Fixes

- Skip generating an unreleased section when all pending fragments are non-bumping after a release (with no existing unreleased or prerelease bump), leaving those fragments in `changelog.d/` to ship with the next release.
