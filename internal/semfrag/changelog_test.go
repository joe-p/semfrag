package semfrag

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

var (
	testOrder = []string{"Breaking Changes", "Fixes", "Features"}
	testBump  = map[string]BumpLevel{"Breaking Changes": BumpMajor, "Fixes": BumpPatch, "Features": BumpMinor}
	testDate  = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
)

const releasedOn = "January 1st, 2026"

func orderWith(extra ...string) []string {
	return append(append([]string{}, testOrder...), extra...)
}

func makeRoot(t *testing.T) (root, dir, output string) {
	t.Helper()
	root = t.TempDir()
	dir = filepath.Join(root, "changelog.d")
	output = filepath.Join(root, "CHANGELOG.md")
	if err := os.Mkdir(dir, 0o777); err != nil {
		t.Fatalf("Mkdir returned error: %v", err)
	}
	return root, dir, output
}

func makeInitRoot(t *testing.T) (root, dir, output, config string) {
	t.Helper()
	root = t.TempDir()
	return root, filepath.Join(root, "changelog.d"), filepath.Join(root, "CHANGELOG.md"), filepath.Join(root, "semfrag.json")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) returned error: %v", path, err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s) returned error: %v", path, err)
	}
	return string(data)
}

func readDir(t *testing.T, path string) []string {
	t.Helper()
	entries, err := os.ReadDir(path)
	if err != nil {
		t.Fatalf("ReadDir(%s) returned error: %v", path, err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names
}

func TestGenerateReadsVersionFromChangelog(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.0\n\n## Features\n\n- Released 1.0!\n")
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n\n- Some fix\n")

	first, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, first.Version, "1.0.1")
	assertEqual(t, first.Previous, "1.0.0")
	assertEqual(t, first.Level, BumpPatch)
	assertEqual(t, readFile(t, output), "# 1.0.1 - UNRELEASED\n\n## Fixes\n\n- Some fix\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")
	assertEqual(t, readDir(t, dir), []string{})

	writeFile(t, filepath.Join(dir, "feat.md"), "## Features\n\n- A new feature!\n")
	second, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, second.Version, "1.1.0")
	assertEqual(t, second.Level, BumpMinor)
	assertEqual(t, readFile(t, output), "# 1.1.0 - UNRELEASED\n\n## Fixes\n\n- Some fix\n\n## Features\n\n- A new feature!\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")
}

func TestGenerateKeepsInitialUnreleasedVersion(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n\n- Some fix\n")

	first, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, first.Version, "1.0.0")
	assertEqual(t, first.Previous, "")
	assertEqual(t, readFile(t, output), "# 1.0.0 - UNRELEASED\n\n## Fixes\n\n- Some fix\n")

	writeFile(t, filepath.Join(dir, "feat.md"), "## Features\n\n- A new feature!\n")
	second, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, second.Version, "1.0.0")
	assertEqual(t, readFile(t, output), "# 1.0.0 - UNRELEASED\n\n## Fixes\n\n- Some fix\n\n## Features\n\n- A new feature!\n")
}

func TestGenerateIsIdempotentWhenFragmentsKept(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n\n- Some fix\n")

	options := GenerateOptions{Dir: dir, Output: output, Clear: false, DryRun: false, Order: testOrder, Bump: testBump}
	if _, err := Generate(options); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if _, err := Generate(options); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, strings.Count(readFile(t, output), "- Some fix"), 1)
}

func TestGeneratePreservesRawSectionsAndNestedMarkdown(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, filepath.Join(dir, "details.md"), "## Details\n\nSome **bold** text.\n\n### Nested\n\n- item\n")

	result, err := Generate(GenerateOptions{
		Dir:    dir,
		Output: output,
		Clear:  true,
		DryRun: false,
		Order:  orderWith("Details"),
		Bump:   testBump,
		Types:  SectionTypes{"Details": SectionRaw},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Version, "1.0.0")
	assertEqual(t, readFile(t, output), "# 1.0.0 - UNRELEASED\n\n## Details\n\nSome **bold** text.\n\n### Nested\n\n- item\n")
}

func TestGenerateIsIdempotentForRawSections(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, filepath.Join(dir, "details.md"), "## Details\n\nLine one.\n\nLine two.\n")

	options := GenerateOptions{
		Dir:    dir,
		Output: output,
		Clear:  false,
		DryRun: false,
		Order:  []string{"Details"},
		Bump:   map[string]BumpLevel{},
		Types:  SectionTypes{"Details": SectionRaw},
	}
	if _, err := Generate(options); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if _, err := Generate(options); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, strings.Count(readFile(t, output), "Line one."), 1)
}

func TestPromoteStableMergesRawSectionsFromPrereleases(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.1 - UNRELEASED\n\n## Details\n\nNew details.\n\n# 1.0.1-alpha.1\n\n## Details\n\nOld details.\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	result, err := Promote(PromoteOptions{
		Output:  output,
		Dir:     dir,
		DryRun:  false,
		Channel: ChannelStable,
		Order:   orderWith("Details"),
		Types:   SectionTypes{"Details": SectionRaw},
		Now:     testDate,
	})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result, PromoteResult{Version: "1.0.1", Written: true})
	assertEqual(t, readFile(t, output), "# 1.0.1 - "+releasedOn+"\n\n## Details\n\nNew details.\n\nOld details.\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")
}

func TestGenerateDoesNothingWithoutFragments(t *testing.T) {
	_, dir, output := makeRoot(t)

	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Written, false)
	assertEqual(t, len(result.Fragments), 0)
	assertEqual(t, fileExists(output), false)
}

func TestGenerateSkipsNonBumpingFragmentsAfterRelease(t *testing.T) {
	_, dir, output := makeRoot(t)
	original := "# 1.2.3\n\n## Features\n\n- old\n"
	writeFile(t, output, original)
	docs := filepath.Join(dir, "docs.md")
	writeFile(t, docs, "## Docs\n\n- docs\n")

	order := orderWith("Docs")
	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: order, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Written, false)
	assertEqual(t, result.Entry, "")
	assertEqual(t, result.Version, "")
	assertEqual(t, result.Level, BumpLevel(""))
	assertEqual(t, result.Previous, "1.2.3")
	assertEqual(t, result.Fragments, []string{"docs.md"})
	assertEqual(t, len(result.Cleared), 0)
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, fileExists(docs), true)

	// Once a bumping fragment arrives, both merge into the next unreleased section.
	fix := filepath.Join(dir, "fix.md")
	writeFile(t, fix, "## Fixes\n\n- fix\n")
	next, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: order, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, next.Written, true)
	assertEqual(t, next.Version, "1.2.4")
	assertEqual(t, next.Level, BumpPatch)
	assertEqual(t, next.Cleared, []string{"docs.md", "fix.md"})
	assertEqual(t, readFile(t, output), "# 1.2.4 - UNRELEASED\n\n## Fixes\n\n- fix\n\n## Docs\n\n- docs\n\n# 1.2.3\n\n## Features\n\n- old\n")
	assertEqual(t, fileExists(docs), false)
	assertEqual(t, fileExists(fix), false)
}

func TestGenerateMergesNonBumpingFragmentsIntoExistingUnreleasedBump(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.3.0 - UNRELEASED\n\n## Features\n\n- feat\n\n# 1.2.3\n\n## Features\n\n- old\n")
	docs := filepath.Join(dir, "docs.md")
	writeFile(t, docs, "## Docs\n\n- docs\n")

	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: orderWith("Docs"), Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Written, true)
	assertEqual(t, result.Version, "1.3.0")
	assertEqual(t, result.Level, BumpMinor)
	assertEqual(t, result.Cleared, []string{"docs.md"})
	assertEqual(t, readFile(t, output), "# 1.3.0 - UNRELEASED\n\n## Features\n\n- feat\n\n## Docs\n\n- docs\n\n# 1.2.3\n\n## Features\n\n- old\n")
	assertEqual(t, fileExists(docs), false)
}

func TestGenerateKeepsQueuedVersionForNonBumpingFragments(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.3.0 - UNRELEASED\n\n# 1.2.3\n\n## Features\n\n- old\n")
	writeFile(t, filepath.Join(dir, "docs.md"), "## Docs\n\n- docs\n")

	order := orderWith("Docs")
	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, Order: order, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Version, "1.3.0")
	assertEqual(t, result.Level, BumpLevel(""))
	assertEqual(t, result.Cleared, []string{"docs.md"})
	assertEqual(t, readFile(t, output), "# 1.3.0 - UNRELEASED\n\n## Docs\n\n- docs\n\n# 1.2.3\n\n## Features\n\n- old\n")

	promoted, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelStable, Order: order, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, promoted.Version, "1.3.0")
}

func TestGenerateSkipsNonBumpingFragmentsDuringPrereleaseCycle(t *testing.T) {
	_, dir, output := makeRoot(t)
	original := "# 1.3.0-alpha.1 - " + releasedOn + "\n\n## Features\n\n- feat\n\n# 1.2.3\n\n## Features\n\n- old\n"
	writeFile(t, output, original)
	docs := filepath.Join(dir, "docs.md")
	writeFile(t, docs, "## Docs\n\n- docs\n")

	order := orderWith("Docs")
	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: order, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Written, false)
	assertEqual(t, result.Skipped, true)
	assertEqual(t, result.Entry, "")
	assertEqual(t, result.Version, "")
	assertEqual(t, result.Level, BumpLevel(""))
	assertEqual(t, result.Previous, "1.2.3")
	assertEqual(t, result.Fragments, []string{"docs.md"})
	assertEqual(t, len(result.Cleared), 0)
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, fileExists(docs), true)

	// Once a bumping fragment arrives, both merge into the next unreleased section.
	fix := filepath.Join(dir, "fix.md")
	writeFile(t, fix, "## Fixes\n\n- fix\n")
	next, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: order, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, next.Written, true)
	assertEqual(t, next.Skipped, false)
	assertEqual(t, next.Version, "1.3.0")
	assertEqual(t, next.Level, BumpPatch)
	assertEqual(t, next.Cleared, []string{"docs.md", "fix.md"})
	assertEqual(t, readFile(t, output), "# 1.3.0 - UNRELEASED\n\n## Fixes\n\n- fix\n\n## Docs\n\n- docs\n\n"+original)
	assertEqual(t, fileExists(docs), false)
	assertEqual(t, fileExists(fix), false)
}

func TestGenerateSkipsNonBumpingFragmentsDuringInitialPrereleaseCycle(t *testing.T) {
	_, dir, output := makeRoot(t)
	original := "# 0.1.0-beta.1 - " + releasedOn + "\n\n## Features\n\n- feat\n"
	writeFile(t, output, original)
	docs := filepath.Join(dir, "docs.md")
	writeFile(t, docs, "## Docs\n\n- docs\n")

	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: orderWith("Docs"), Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Written, false)
	assertEqual(t, result.Skipped, true)
	assertEqual(t, result.Entry, "")
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, fileExists(docs), true)
}

func TestPromoteFoldsPendingNonBumpingFragmentsIntoPrereleaseAndStable(t *testing.T) {
	_, dir, output := makeRoot(t)
	original := "# 1.3.0-beta.1 - " + releasedOn + "\n\n## Features\n\n- feat\n\n# 1.2.3\n\n## Features\n\n- old\n"
	writeFile(t, output, original)
	docs := filepath.Join(dir, "docs.md")
	writeFile(t, docs, "## Docs\n\n- docs\n")
	order := orderWith("Docs")

	// Dry-run validates and succeeds without writing or clearing.
	dry, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelRC, DryRun: true, Order: order, Bump: testBump, Now: testDate})
	if err != nil {
		t.Fatalf("Promote dry-run returned error: %v", err)
	}
	assertEqual(t, dry, PromoteResult{Version: "1.3.0-rc.1", Written: false})
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, fileExists(docs), true)

	// Promoting beta -> rc folds the non-bumping fragment in and clears it.
	rc, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelRC, Order: order, Bump: testBump, Now: testDate})
	if err != nil {
		t.Fatalf("Promote rc returned error: %v", err)
	}
	assertEqual(t, rc, PromoteResult{Version: "1.3.0-rc.1", Written: true})
	assertEqual(t, readFile(t, output), "# 1.3.0-rc.1 - "+releasedOn+"\n\n## Features\n\n- feat\n\n## Docs\n\n- docs\n\n# 1.2.3\n\n## Features\n\n- old\n")
	assertEqual(t, fileExists(docs), false)

	// Another non-bumping fragment added before stable is folded into stable.
	moreDocs := filepath.Join(dir, "more-docs.md")
	writeFile(t, moreDocs, "## Docs\n\n- more docs\n")
	stable, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelStable, Order: order, Bump: testBump, Now: testDate})
	if err != nil {
		t.Fatalf("Promote stable returned error: %v", err)
	}
	assertEqual(t, stable, PromoteResult{Version: "1.3.0", Written: true})
	assertEqual(t, readFile(t, output), "# 1.3.0 - "+releasedOn+"\n\n## Features\n\n- feat\n\n## Docs\n\n- more docs\n- docs\n\n# 1.2.3\n\n## Features\n\n- old\n")
	assertEqual(t, fileExists(moreDocs), false)
}

func TestPromoteKeepsHistoricalSectionTitlesWithPendingFragments(t *testing.T) {
	for _, channel := range []PromoteChannel{ChannelRC, ChannelStable} {
		t.Run(string(channel), func(t *testing.T) {
			_, dir, output := makeRoot(t)
			original := "# 1.3.0-beta.1\n\n## Bug Fixes\n\n- Fix a crash\n\n# 1.2.3\n\n## Features\n\n- Old\n"
			writeFile(t, output, original)
			writeFile(t, filepath.Join(dir, "docs.md"), "## Docs\n\n- Update docs\n")
			options := PromoteOptions{Output: output, Dir: dir, Channel: channel, Order: orderWith("Docs"), Bump: testBump, Now: testDate, DryRun: true}

			dry, err := Promote(options)
			if err != nil {
				t.Fatalf("Promote dry-run returned error: %v", err)
			}
			assertEqual(t, dry.Written, false)
			assertEqual(t, readFile(t, output), original)
			assertEqual(t, readDir(t, dir), []string{"docs.md"})

			options.DryRun = false
			result, err := Promote(options)
			if err != nil {
				t.Fatalf("Promote returned error: %v", err)
			}
			version := "1.3.0"
			if channel == ChannelRC {
				version += "-rc.1"
			}
			assertEqual(t, result, PromoteResult{Version: version, Written: true})
			assertEqual(t, readFile(t, output), "# "+version+" - "+releasedOn+"\n\n## Docs\n\n- Update docs\n\n## Bug Fixes\n\n- Fix a crash\n\n# 1.2.3\n\n## Features\n\n- Old\n")
			assertEqual(t, len(readDir(t, dir)), 0)
		})
	}
}

func TestPromoteCanBeRetriedAfterStagingOrWriteFails(t *testing.T) {
	for _, failure := range []string{"fragment staging", "changelog write"} {
		t.Run(failure, func(t *testing.T) {
			root, dir, output := makeRoot(t)
			original := "# 1.3.0-beta.1\n\n## Fixes\n\n- Fix\n"
			first := filepath.Join(dir, "a.md")
			second := filepath.Join(dir, "b.md")
			writeFile(t, output, original)
			writeFile(t, first, "## Docs\n\n- First\n")
			writeFile(t, second, "## Docs\n\n- Second\n")
			options := PromoteOptions{Output: output, Dir: dir, Channel: ChannelRC, Order: orderWith("Docs"), Bump: testBump, Now: testDate}
			originalRename := renameFile
			t.Cleanup(func() { renameFile = originalRename })
			renameFile = func(from, to string) error {
				if (failure == "fragment staging" && from == second) || (failure == "changelog write" && filepath.Base(to) == filepath.Base(output)) {
					if fileExists(first) {
						t.Error("first fragment was not staged before the failure")
					}
					return os.ErrPermission
				}
				return originalRename(from, to)
			}

			_, err := Promote(options)
			if !errors.Is(err, os.ErrPermission) {
				t.Fatalf("expected permission error, got %v", err)
			}
			assertEqual(t, readFile(t, output), original)
			assertEqual(t, readDir(t, root), []string{"CHANGELOG.md", "changelog.d"})
			assertEqual(t, readDir(t, dir), []string{"a.md", "b.md"})
			assertEqual(t, readFile(t, first), "## Docs\n\n- First\n")
			assertEqual(t, readFile(t, second), "## Docs\n\n- Second\n")

			renameFile = originalRename
			result, err := Promote(options)
			if err != nil {
				t.Fatalf("promotion retry returned error: %v", err)
			}
			assertEqual(t, result, PromoteResult{Version: "1.3.0-rc.1", Written: true})
			assertEqual(t, readFile(t, output), "# 1.3.0-rc.1 - "+releasedOn+"\n\n## Fixes\n\n- Fix\n\n## Docs\n\n- First\n- Second\n")
			assertEqual(t, len(readDir(t, dir)), 0)
		})
	}
}

func TestPromoteKeepsFragmentsEditedWhileStaging(t *testing.T) {
	_, dir, output := makeRoot(t)
	first := filepath.Join(dir, "a.md")
	second := filepath.Join(dir, "b.md")
	writeFile(t, output, "# 1.3.0-beta.1\n\n## Fixes\n\n- Fix\n")
	writeFile(t, first, "## Docs\n\n- First\n")
	writeFile(t, second, "## Docs\n\n- Second\n")

	originalRename := renameFile
	t.Cleanup(func() { renameFile = originalRename })
	renameFile = func(from, to string) error {
		if from == first {
			writeFile(t, second, "## Docs\n\n- Edited second\n")
		}
		return originalRename(from, to)
	}

	_, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelRC, Order: orderWith("Docs"), Bump: testBump, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, readFile(t, output), "# 1.3.0-rc.1 - "+releasedOn+"\n\n## Fixes\n\n- Fix\n\n## Docs\n\n- First\n- Second\n")
	assertEqual(t, readDir(t, dir), []string{"b.md"})
	assertEqual(t, readFile(t, second), "## Docs\n\n- Edited second\n")
}

func TestPromoteRejectsPendingBumpingOrInvalidFragmentsDuringPrerelease(t *testing.T) {
	_, dir, output := makeRoot(t)
	original := "# 1.3.0-beta.1 - " + releasedOn + "\n\n## Features\n\n- feat\n\n# 1.2.3\n\n## Features\n\n- old\n"
	writeFile(t, output, original)
	order := orderWith("Docs")

	fix := filepath.Join(dir, "fix.md")
	writeFile(t, fix, "## Fixes\n\n- fix\n")
	_, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelStable, Order: order, Bump: testBump, Now: testDate})
	assertErrorContains(t, err, "pending fragment")
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, fileExists(fix), true)
	os.Remove(fix)

	bad := filepath.Join(dir, "bad.md")
	writeFile(t, bad, "## Unknown\n\n- oops\n")
	_, err = Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelStable, Order: order, Bump: testBump, Now: testDate})
	assertErrorContains(t, err, `unknown changelog section "## Unknown"`)
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, fileExists(bad), true)
}

func TestGenerateAllowsNonBumpingFragmentsForInitialRelease(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 0.1.0 - UNRELEASED\n")
	docs := filepath.Join(dir, "docs.md")
	writeFile(t, docs, "## Docs\n\n- docs\n")

	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: orderWith("Docs"), Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Written, true)
	assertEqual(t, result.Version, "0.1.0")
	assertEqual(t, result.Previous, "")
	assertEqual(t, result.Cleared, []string{"docs.md"})
	assertEqual(t, readFile(t, output), "# 0.1.0 - UNRELEASED\n\n## Docs\n\n- docs\n")
}

func TestGenerateValidatesNonBumpingFragmentsBeforeSkipping(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.2.3\n\n## Features\n\n- old\n")
	writeFile(t, filepath.Join(dir, "bad.md"), "## Unknown\n\n- oops\n")

	_, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: true, Order: orderWith("Docs"), Bump: testBump})
	assertErrorContains(t, err, `unknown changelog section "## Unknown"`)
}

func TestPromoteStableRemovesUnreleasedMarker(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.1.0 - UNRELEASED\n\n## Features\n\n- A new feature!\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	result, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result, PromoteResult{Version: "1.1.0", Written: true})
	assertEqual(t, readFile(t, output), "# 1.1.0 - "+releasedOn+"\n\n## Features\n\n- A new feature!\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")
}

func TestLatestReturnsMostRecentReleasedVersion(t *testing.T) {
	_, _, output := makeRoot(t)
	writeFile(t, output, "# 1.2.0 - UNRELEASED\n\n## Features\n\n- Pending\n\n# 1.1.0\n\n## Features\n\n- Released\n\n# 1.0.0\n\n## Features\n\n- Old\n")

	result, err := Latest(LatestOptions{Output: output})
	if err != nil {
		t.Fatalf("Latest returned error: %v", err)
	}
	assertEqual(t, result, LatestResult{Version: "1.1.0"})
}

func TestLatestTreatsPrereleaseAsReleased(t *testing.T) {
	_, _, output := makeRoot(t)
	writeFile(t, output, "# 1.1.0 - UNRELEASED\n\n## Fixes\n\n- Pending\n\n# 1.0.1-alpha.1\n\n## Fixes\n\n- Preview\n\n# 1.0.0\n\n## Features\n\n- Old\n")

	result, err := Latest(LatestOptions{Output: output})
	if err != nil {
		t.Fatalf("Latest returned error: %v", err)
	}
	assertEqual(t, result, LatestResult{Version: "1.0.1-alpha.1"})
}

func TestLatestFailsWithoutReleasedVersion(t *testing.T) {
	_, _, output := makeRoot(t)
	writeFile(t, output, "# 1.0.0 - UNRELEASED\n\n## Features\n\n- Pending\n")

	_, err := Latest(LatestOptions{Output: output})
	assertErrorContains(t, err, "no released version")
}

func TestNotesReturnsBodyOfLatestRelease(t *testing.T) {
	_, _, output := makeRoot(t)
	writeFile(t, output, "# 1.2.0 - UNRELEASED\n\n## Features\n\n- Pending\n\n# 1.1.0\n\n## Fixes\n\n- Fixed\n\n## Features\n\n- Added\n\n# 1.0.0\n\n## Features\n\n- Old\n")

	result, err := Notes(NotesOptions{Output: output})
	if err != nil {
		t.Fatalf("Notes returned error: %v", err)
	}
	assertEqual(t, result, NotesResult{Version: "1.1.0", Notes: "## Fixes\n\n- Fixed\n\n## Features\n\n- Added"})
}

func TestNotesTreatsPrereleaseAsLatestRelease(t *testing.T) {
	_, _, output := makeRoot(t)
	writeFile(t, output, "# 1.1.0 - UNRELEASED\n\n## Fixes\n\n- Pending\n\n# 1.0.1-alpha.1\n\n## Fixes\n\n- Preview\n\n# 1.0.0\n\n## Features\n\n- Old\n")

	result, err := Notes(NotesOptions{Output: output})
	if err != nil {
		t.Fatalf("Notes returned error: %v", err)
	}
	assertEqual(t, result, NotesResult{Version: "1.0.1-alpha.1", Notes: "## Fixes\n\n- Preview"})
}

func TestNotesExcludesSectionsNotShownInReleaseNotes(t *testing.T) {
	_, _, output := makeRoot(t)
	writeFile(t, output, "# 1.2.0\n\n## Features\n\n- Added\n\n## Internal\n\n- Run prettier --fix\n")

	result, err := Notes(NotesOptions{Output: output, Exclude: []string{"Internal"}})
	if err != nil {
		t.Fatalf("Notes returned error: %v", err)
	}
	assertEqual(t, result, NotesResult{Version: "1.2.0", Notes: "## Features\n\n- Added"})

	all, err := Notes(NotesOptions{Output: output})
	if err != nil {
		t.Fatalf("Notes returned error: %v", err)
	}
	assertEqual(t, all.Notes, "## Features\n\n- Added\n\n## Internal\n\n- Run prettier --fix")
}

func TestNotesPreservesVisibleMarkdown(t *testing.T) {
	_, _, output := makeRoot(t)
	fixes := "##   Fixes\n- First line  \n  continued\n\n```md\n## Internal\n```\n\n"
	internal := "## Internal\n\n```md\n## Features\n```\n\n- Hide me\n\n"
	features := "## Features\n\n- Added"
	writeFile(t, output, "# 1.2.0\n\n"+fixes+internal+features+"\n")

	for _, test := range []struct {
		name    string
		exclude []string
		want    string
	}{
		{"no exclusions", nil, fixes + internal + features},
		{"exclude internal", []string{"Internal"}, fixes + features},
		{"exclude all", []string{"Fixes", "Internal", "Features"}, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := Notes(NotesOptions{Output: output, Exclude: test.exclude})
			if err != nil {
				t.Fatalf("Notes returned error: %v", err)
			}
			assertEqual(t, result.Notes, test.want)
		})
	}
}

func TestGenerateKeepsChangelogOnlySectionsInChangelog(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.2.3\n\n## Features\n\n- Old\n")
	writeFile(t, filepath.Join(dir, "internal.md"), "## Internal\n\n- Run prettier --fix\n")
	writeFile(t, filepath.Join(dir, "feature.md"), "## Features\n\n- New feature\n")

	result, err := Generate(GenerateOptions{
		Dir:    dir,
		Output: output,
		Clear:  true,
		DryRun: false,
		Order:  []string{"Features", "Internal"},
		Bump:   map[string]BumpLevel{"Features": BumpMinor},
	})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Version, "1.3.0")
	assertEqual(t, result.Level, BumpMinor)
	assertEqual(t, readFile(t, output), "# 1.3.0 - UNRELEASED\n\n## Features\n\n- New feature\n\n## Internal\n\n- Run prettier --fix\n\n# 1.2.3\n\n## Features\n\n- Old\n")
}

func TestNotesFailsWithoutReleasedVersion(t *testing.T) {
	_, _, output := makeRoot(t)
	writeFile(t, output, "# 1.0.0 - UNRELEASED\n\n## Features\n\n- Pending\n")

	_, err := Notes(NotesOptions{Output: output})
	assertErrorContains(t, err, "no released version")
}

func TestPromoteStableFailsWithoutUnreleasedSection(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	_, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable})
	assertErrorContains(t, err, "cannot promote stable to stable")
}

func TestPromoteFailsWhileFragmentsPending(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.1.0 - UNRELEASED\n\n## Features\n\n- A new feature!\n")
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n\n- Some fix\n")

	_, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable})
	assertErrorContains(t, err, "pending fragment")
}

func TestPromoteDryRunDoesNotWrite(t *testing.T) {
	_, dir, output := makeRoot(t)
	before := "# 1.1.0 - UNRELEASED\n\n## Features\n\n- A new feature!\n"
	writeFile(t, output, before)

	result, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: true, Channel: ChannelStable})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result.Written, false)
	assertEqual(t, readFile(t, output), before)
}

func TestPrereleaseFlow(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.1 - UNRELEASED\n\n## Fixes\n\n- Fixed a bug\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	alpha, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelAlpha, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, alpha, PromoteResult{Version: "1.0.1-alpha.1", Written: true})
	assertEqual(t, readFile(t, output), "# 1.0.1-alpha.1 - "+releasedOn+"\n\n## Fixes\n\n- Fixed a bug\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n\n- Some new fix\n")
	generated, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, generated.Version, "1.0.1")
	assertEqual(t, generated.Previous, "1.0.0")
	assertEqual(t, readFile(t, output), "# 1.0.1 - UNRELEASED\n\n## Fixes\n\n- Some new fix\n\n# 1.0.1-alpha.1 - "+releasedOn+"\n\n## Fixes\n\n- Fixed a bug\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	final, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable, Order: testOrder, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, final, PromoteResult{Version: "1.0.1", Written: true})
	assertEqual(t, readFile(t, output), "# 1.0.1 - "+releasedOn+"\n\n## Fixes\n\n- Some new fix\n- Fixed a bug\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")
}

func TestPromoteAlphaIncrementsSameChannel(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.1 - UNRELEASED\n\n## Fixes\n\n- More\n\n# 1.0.1-alpha.1\n\n## Fixes\n\n- First\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	result, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelAlpha, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result.Version, "1.0.1-alpha.2")
	assertEqual(t, strings.HasPrefix(readFile(t, output), "# 1.0.1-alpha.2 - January 1st, 2026\n"), true)
}

func TestPromoteResetsNumberWhenSwitchingChannel(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.1 - UNRELEASED\n\n## Fixes\n\n- More\n\n# 1.0.1-alpha.2\n\n## Fixes\n\n- First\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	result, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelBeta})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result.Version, "1.0.1-beta.1")
}

func TestPromoteStablePromotesTopPrerelease(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.1-alpha.2\n\n## Fixes\n\n- More\n\n# 1.0.1-alpha.1\n\n## Fixes\n\n- First\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	result, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result, PromoteResult{Version: "1.0.1", Written: true})
	assertEqual(t, readFile(t, output), "# 1.0.1 - "+releasedOn+"\n\n## Fixes\n\n- More\n- First\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")
}

func TestPromoteStableMergesSupersededPrereleases(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 9.3.0-beta.1 - "+releasedOn+"\n\n## Features\n\n- New feature\n\n# 9.2.5-beta.1 - "+releasedOn+"\n\n## Fixes\n\n- Earlier fix\n\n# 9.2.4 - "+releasedOn+"\n\n## Features\n\n- Old\n")

	result, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable, Order: testOrder, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result, PromoteResult{Version: "9.3.0", Written: true})
	assertEqual(t, readFile(t, output), "# 9.3.0 - "+releasedOn+"\n\n## Fixes\n\n- Earlier fix\n\n## Features\n\n- New feature\n\n# 9.2.4 - "+releasedOn+"\n\n## Features\n\n- Old\n")

	notes, err := Notes(NotesOptions{Output: output})
	if err != nil {
		t.Fatalf("Notes returned error: %v", err)
	}
	assertEqual(t, notes, NotesResult{Version: "9.3.0", Notes: "## Fixes\n\n- Earlier fix\n\n## Features\n\n- New feature"})
}

func TestPromoteStableRejectsHigherPendingPrerelease(t *testing.T) {
	_, dir, output := makeRoot(t)
	before := "# 9.3.0-beta.2\n\n## Features\n\n- Current feature\n\n" +
		"# 9.4.0-alpha.1\n\n## Features\n\n- Future feature\n\n" +
		"# 9.2.5-beta.1\n\n## Fixes\n\n- Earlier fix\n\n" +
		"# 9.2.4\n\n## Fixes\n\n- Already released\n"
	writeFile(t, output, before)

	for _, dryRun := range []bool{true, false} {
		result, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: ChannelStable, DryRun: dryRun, Order: testOrder, Now: testDate})
		assertErrorContains(t, err, "cannot promote to 9.3.0: pending prerelease 9.4.0-alpha.1 targets a higher version")
		assertEqual(t, result, PromoteResult{})
		assertEqual(t, readFile(t, output), before)
	}
}

func TestPromoteStableMergesUnreleasedAndSupersededPrereleases(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 9.3.0 - UNRELEASED\n\n## Fixes\n\n- Second fix\n\n# 9.3.0-beta.1 - "+releasedOn+"\n\n## Features\n\n- New feature\n\n# 9.2.5-beta.1 - "+releasedOn+"\n\n## Fixes\n\n- Earlier fix\n\n# 9.2.4 - "+releasedOn+"\n\n## Features\n\n- Old\n")

	result, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable, Order: testOrder, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, result, PromoteResult{Version: "9.3.0", Written: true})
	assertEqual(t, readFile(t, output), "# 9.3.0 - "+releasedOn+"\n\n## Fixes\n\n- Second fix\n- Earlier fix\n\n## Features\n\n- New feature\n\n# 9.2.4 - "+releasedOn+"\n\n## Features\n\n- Old\n")
}

func TestPromoteRejectsUnreleasedBelowTop(t *testing.T) {
	_, dir, output := makeRoot(t)
	before := "# 9.3.0-beta.1\n\n## Features\n\n- Current feature\n\n" +
		"# 9.2.5 - UNRELEASED\n\n## Fixes\n\n- Stray unreleased fix\n\n" +
		"# 9.2.4\n\n## Fixes\n\n- Already released\n"
	writeFile(t, output, before)

	for _, channel := range []PromoteChannel{ChannelStable, ChannelBeta} {
		result, err := Promote(PromoteOptions{Output: output, Dir: dir, Channel: channel, DryRun: false, Order: testOrder, Now: testDate})
		assertErrorContains(t, err, "an UNRELEASED section must appear only at the top of the changelog")
		assertEqual(t, result, PromoteResult{})
		assertEqual(t, readFile(t, output), before)
	}
}

func TestPrereleaseFailsWithoutUnreleasedSection(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	_, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelAlpha})
	assertErrorContains(t, err, "cannot promote stable to alpha")
}

func TestPromoteEnforcesPrereleaseLadder(t *testing.T) {
	_, dir, output := makeRoot(t)
	cases := []struct {
		markdown string
		channel  PromoteChannel
	}{
		{"# 1.0.1-beta.1\n\n## Fixes\n- fix\n", ChannelAlpha},
		{"# 1.0.1-rc.1\n\n## Fixes\n- fix\n", ChannelAlpha},
		{"# 1.0.1-rc.1\n\n## Fixes\n- fix\n", ChannelBeta},
		{"# 1.0.1\n\n## Fixes\n- fix\n", ChannelRC},
	}
	for _, test := range cases {
		writeFile(t, output, test.markdown)
		_, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: test.channel})
		assertErrorContains(t, err, "cannot promote")
		assertErrorContains(t, err, " to "+string(test.channel))
		assertEqual(t, readFile(t, output), test.markdown)
	}
}

func TestPromoteAdvancesTopPrereleaseUpLadder(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# 1.0.1-alpha.1\n\n## Fixes\n\n- First\n\n# 1.0.0\n\n## Features\n\n- Released 1.0!\n")

	beta, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelBeta, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, beta, PromoteResult{Version: "1.0.1-beta.1", Written: true})
	assertEqual(t, strings.HasPrefix(readFile(t, output), "# 1.0.1-beta.1 - "), true)

	rc, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelRC, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, rc, PromoteResult{Version: "1.0.1-rc.1", Written: true})
	assertEqual(t, strings.HasPrefix(readFile(t, output), "# 1.0.1-rc.1 - "), true)

	stable, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable, Now: testDate})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, stable, PromoteResult{Version: "1.0.1", Written: true})
	assertEqual(t, strings.HasPrefix(readFile(t, output), "# 1.0.1 - "), true)
}

func TestGenerateAndPromotePreservePreamble(t *testing.T) {
	_, dir, output := makeRoot(t)
	preamble := "# Changelog\n\nRelease notes for this project.\n\n"
	writeFile(t, output, preamble+"# 1.0.0\n\n## Fixes\n\n- Old fix\n")
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n\n- New fix\n")

	if _, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, strings.HasPrefix(readFile(t, output), preamble+"# 1.0.1 - UNRELEASED\n"), true)

	if _, err := Promote(PromoteOptions{Dir: dir, Output: output, DryRun: false, Channel: ChannelAlpha, Now: testDate}); err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, strings.HasPrefix(readFile(t, output), preamble+"# 1.0.1-alpha.1 - "+releasedOn+"\n"), true)

	if _, err := Promote(PromoteOptions{Dir: dir, Output: output, DryRun: false, Channel: ChannelStable, Now: testDate}); err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, strings.HasPrefix(readFile(t, output), preamble+"# 1.0.1 - "+releasedOn+"\n"), true)
}

func TestGeneratePreservesPreambleWhenCreatingFirstVersion(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, output, "# Changelog\n\nProject notes.\n")
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n- fix\n")

	if _, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, strings.HasPrefix(readFile(t, output), "# Changelog\n\nProject notes.\n\n# 1.0.0 - UNRELEASED"), true)
}

func TestInvalidFragmentsLeaveEverythingUntouched(t *testing.T) {
	_, dir, output := makeRoot(t)
	original := "# 1.0.0\n\n## Fixes\n- Old fix\n"
	writeFile(t, output, original)
	writeFile(t, filepath.Join(dir, "good.md"), "## Fixes\n- Good fix\n")
	writeFile(t, filepath.Join(dir, "bad.md"), "Forgot the heading\n")

	_, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	assertErrorContains(t, err, "bad.md: line 1")
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, readDir(t, dir), []string{"bad.md", "good.md"})
}

func TestInvalidVersionHeadingsCannotDiscardHistory(t *testing.T) {
	_, dir, output := makeRoot(t)
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n- new\n")
	for _, original := range []string{
		"# 01.2.3\n\n## Fixes\n- old\n",
		"# 1.2.3\n\n## Fixes\n- old\n\n# 1.2.4 - UNRELEASED\n\n## Fixes\n- pending\n",
	} {
		writeFile(t, output, original)
		_, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
		if err == nil {
			t.Fatalf("expected error for %q", original)
		}
		if !strings.Contains(err.Error(), "invalid semantic version") && !strings.Contains(err.Error(), "only at the top") {
			t.Fatalf("unexpected error: %v", err)
		}
		assertEqual(t, readFile(t, output), original)
		assertEqual(t, readDir(t, dir), []string{"fix.md"})
	}
}

func TestStdoutGenerationReadsInputWithoutWriting(t *testing.T) {
	_, dir, output := makeRoot(t)
	original := "# 2.3.4\n\n## Fixes\n- old\n"
	writeFile(t, output, original)
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n- new\n")

	result, err := Generate(GenerateOptions{Dir: dir, Output: "-", Input: output, Clear: true, DryRun: false, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Version, "2.3.5")
	assertEqual(t, result.Written, false)
	assertEqual(t, result.Cleared, []string{})
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, readDir(t, dir), []string{"fix.md"})
}

func TestFragmentEditsDuringWritingAreKept(t *testing.T) {
	_, dir, output := makeRoot(t)
	file := filepath.Join(dir, "fix.md")
	writeFile(t, file, "## Fixes\n- original\n")

	originalRename := renameFile
	var onRename func()
	renameFile = func(oldPath, newPath string) error {
		if err := originalRename(oldPath, newPath); err != nil {
			return err
		}
		if onRename != nil {
			onRename()
		}
		return nil
	}
	defer func() { renameFile = originalRename }()

	onRename = func() {
		writeFile(t, file, "## Fixes\n- edited\n")
		writeFile(t, filepath.Join(dir, "new.md"), "## Fixes\n- added\n")
	}
	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false})
	onRename = nil
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Fragments, []string{"fix.md"})
	assertEqual(t, result.Cleared, []string{})
	assertEqual(t, strings.Contains(readFile(t, output), "- original"), true)
	assertEqual(t, readDir(t, dir), []string{"fix.md", "new.md"})
	assertEqual(t, readFile(t, file), "## Fixes\n- edited\n")
}

func TestFailedAtomicReplacementLeavesOriginalIntact(t *testing.T) {
	root, dir, output := makeRoot(t)
	original := "# 1.0.0\n\n## Fixes\n- old\n"
	writeFile(t, output, original)
	writeFile(t, filepath.Join(dir, "fix.md"), "## Fixes\n- new\n")

	originalRename := renameFile
	failRename := true
	renameFile = func(oldPath, newPath string) error {
		if failRename {
			return errors.New("Simulated rename failure")
		}
		return originalRename(oldPath, newPath)
	}
	defer func() { renameFile = originalRename }()

	_, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	assertErrorContains(t, err, "Simulated rename failure")
	failRename = false
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, readDir(t, dir), []string{"fix.md"})
	assertEqual(t, readDir(t, root), []string{"CHANGELOG.md", "changelog.d"})
}

func TestPromoteChannelsReturnsIndependentSlices(t *testing.T) {
	channels := PromoteChannels()
	channels[0] = "custom"
	assertEqual(t, IsPromoteChannel("custom"), false)
	assertEqual(t, IsPromoteChannel("stable"), true)
	assertEqual(t, PromoteChannels()[0], ChannelStable)
}

func TestInitCreatesUnreleasedChangelogConfigAndDirectory(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)

	result, err := Init(InitOptions{Output: output, Dir: dir, Config: config, DryRun: false})
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	assertEqual(t, result.Version, "1.0.0")
	assertEqual(t, result.Title, "1.0.0 - UNRELEASED")
	assertEqual(t, result.Written, true)
	assertEqual(t, result.Config, config)
	assertEqual(t, result.ConfigWritten, true)
	assertEqual(t, readFile(t, output), "# 1.0.0 - UNRELEASED\n")
	assertEqual(t, readDir(t, dir), []string{})

	parsed, err := ParseConfig(readFile(t, config), config)
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}
	assertEqual(t, parsed, ChangelogConfig{Sections: []SectionConfig{
		{Title: "Breaking Changes", Bump: BumpMajor},
		{Title: "Features", Bump: BumpMinor},
		{Title: "Fixes", Bump: BumpPatch},
	}})
}

func TestInitCanStartAtZero(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)

	result, err := Init(InitOptions{Output: output, Dir: dir, Config: config, Version: "0.1.0", DryRun: false})
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	assertEqual(t, result.Version, "0.1.0")
	assertEqual(t, readFile(t, output), "# 0.1.0 - UNRELEASED\n")

	parsed, err := ParseConfig(readFile(t, config), config)
	if err != nil {
		t.Fatalf("ParseConfig returned error: %v", err)
	}
	assertEqual(t, parsed, ChangelogConfig{Sections: []SectionConfig{
		{Title: "Breaking Changes", Bump: BumpMinor},
		{Title: "Features", Bump: BumpMinor},
		{Title: "Fixes", Bump: BumpPatch},
	}})
}

func TestInitLeavesExistingConfigUntouched(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)
	existing := `{ "sections": [{ "title": "Fixes", "bump": "PATCH" }] }` + "\n"
	writeFile(t, config, existing)

	result, err := Init(InitOptions{Output: output, Dir: dir, Config: config, DryRun: false})
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	assertEqual(t, result.ConfigWritten, false)
	assertEqual(t, readFile(t, config), existing)
}

func TestInitRefusesToOverwriteExistingChangelog(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)
	original := "# 1.0.0\n\n## Features\n\n- Released\n"
	writeFile(t, output, original)

	_, err := Init(InitOptions{Output: output, Dir: dir, Config: config, DryRun: false})
	assertErrorContains(t, err, "already exists")
	assertEqual(t, readFile(t, output), original)
	assertEqual(t, fileExists(config), false)
}

func TestInitRejectsPrereleaseBuildAndInvalidVersions(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)

	for _, version := range []string{"1.0.0-alpha.1", "1.0.0+build", "nope"} {
		_, err := Init(InitOptions{Output: output, Dir: dir, Config: config, Version: version, DryRun: false})
		if err == nil {
			t.Fatalf("expected error for version %q", version)
		}
		if !strings.Contains(err.Error(), "invalid initial version") && !strings.Contains(err.Error(), "invalid semantic version") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	assertEqual(t, fileExists(output), false)
	assertEqual(t, fileExists(config), false)
}

func TestInitDryRunReportsWithoutWriting(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)

	result, err := Init(InitOptions{Output: output, Dir: dir, Config: config, Version: "0.1.0", DryRun: true})
	if err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	assertEqual(t, result.Written, false)
	assertEqual(t, result.ConfigWritten, true)
	assertEqual(t, fileExists(output), false)
	assertEqual(t, fileExists(dir), false)
	assertEqual(t, fileExists(config), false)
}

func TestGenerateKeepsZeroInitialVersion(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)
	if _, err := Init(InitOptions{Output: output, Dir: dir, Config: config, Version: "0.1.0", DryRun: false}); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	writeFile(t, filepath.Join(dir, "breaking.md"), "## Breaking Changes\n\n- Overhaul\n")

	result, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: testOrder, Bump: testBump})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, result.Version, "0.1.0")
	assertEqual(t, result.Previous, "")
	assertEqual(t, readFile(t, output), "# 0.1.0 - UNRELEASED\n\n## Breaking Changes\n\n- Overhaul\n")
}

func TestInitZeroConfigMakesBreakingChangesBumpMinor(t *testing.T) {
	_, dir, output, config := makeInitRoot(t)
	if _, err := Init(InitOptions{Output: output, Dir: dir, Config: config, Version: "0.1.0", DryRun: false}); err != nil {
		t.Fatalf("Init returned error: %v", err)
	}
	loaded, err := ReadConfig(config)
	if err != nil {
		t.Fatalf("ReadConfig returned error: %v", err)
	}

	writeFile(t, filepath.Join(dir, "breaking.md"), "## Breaking Changes\n\n- Overhaul\n")
	if _, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: loaded.Order(), Bump: loaded.Bumps()}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	released, err := Promote(PromoteOptions{Output: output, Dir: dir, DryRun: false, Channel: ChannelStable, Order: loaded.Order()})
	if err != nil {
		t.Fatalf("Promote returned error: %v", err)
	}
	assertEqual(t, released, PromoteResult{Version: "0.1.0", Written: true})

	writeFile(t, filepath.Join(dir, "breaking.md"), "## Breaking Changes\n\n- Another overhaul\n")
	next, err := Generate(GenerateOptions{Dir: dir, Output: output, Clear: true, DryRun: false, Order: loaded.Order(), Bump: loaded.Bumps()})
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	assertEqual(t, next.Version, "0.2.0")
	assertEqual(t, next.Previous, "0.1.0")
}
