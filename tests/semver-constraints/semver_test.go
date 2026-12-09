// Package semverconstraints checks the claims chapter 4 of "Kargo in Action"
// makes about semantic version constraints, in section 4.1.1 "Image
// subscriptions":
//
//   - Table 4.1: each shorthand constraint is equivalent to an explicit range.
//   - A pre-release version such as 1.3.0-rc.1 matches none of those
//     constraints.
//   - A constraint matches pre-releases only when it names a pre-release
//     itself, as ">=1.0.0-0 <2.0.0" does, and 1.0.0-0 is the lowest possible
//     pre-release of 1.0.0.
//
// Kargo reads constraints with github.com/Masterminds/semver/v3, the library
// this test uses, pinned to the version Kargo depends on. See ../README.md for
// how to run it.
package semverconstraints

import (
	"os"
	"regexp"
	"testing"

	"github.com/Masterminds/semver/v3"
)

// tags is every version the tests check a constraint against: releases on
// both sides of each range's bounds, and pre-releases inside and outside them.
var tags = []string{
	"0.9.9", "1.0.0-0", "1.0.0-alpha", "1.0.0", "1.1.9",
	"1.2.0-rc.1", "1.2.0", "1.2.5", "1.3.0-rc.1", "1.3.0", "1.9.9",
	"2.0.0-rc.1", "2.0.0", "2.4.1", "3.0.0",
}

func mustConstraint(t *testing.T, c string) *semver.Constraints {
	t.Helper()
	parsed, err := semver.NewConstraint(c)
	if err != nil {
		t.Fatalf("constraint %q does not parse: %v", c, err)
	}
	return parsed
}

func mustVersion(t *testing.T, v string) *semver.Version {
	t.Helper()
	parsed, err := semver.NewVersion(v)
	if err != nil {
		t.Fatalf("version %q does not parse: %v", v, err)
	}
	return parsed
}

// TestShorthandsMatchTheirRanges checks table 4.1: each shorthand admits
// exactly the versions its explicit range admits.
func TestShorthandsMatchTheirRanges(t *testing.T) {
	rows := []struct{ shorthand, equivalent string }{
		{"^1.2.0", ">=1.2.0 <2.0.0"},
		{"~1.2.0", ">=1.2.0 <1.3.0"},
		{"1.2.x", ">=1.2.0 <1.3.0"},
		{"^1.2.0 || ^2.0.0", ">=1.2.0 <2.0.0 || >=2.0.0 <3.0.0"},
	}
	for _, row := range rows {
		short := mustConstraint(t, row.shorthand)
		long := mustConstraint(t, row.equivalent)
		for _, tag := range tags {
			v := mustVersion(t, tag)
			if short.Check(v) != long.Check(v) {
				t.Errorf("%s: %q matches = %v, but %q matches = %v",
					tag, row.shorthand, short.Check(v), row.equivalent, long.Check(v))
			}
		}
	}
}

// TestPreReleasesMatchOnlyWhenNamed checks the paragraph after table 4.1.
func TestPreReleasesMatchOnlyWhenNamed(t *testing.T) {
	preRelease := mustVersion(t, "1.3.0-rc.1")
	for _, c := range []string{
		"^1.2.0", "~1.2.0", "1.2.x", "^1.2.0 || ^2.0.0",
		">=1.2.0 <2.0.0", ">=1.0.0 <2.0.0",
	} {
		if mustConstraint(t, c).Check(preRelease) {
			t.Errorf("%q matches %s, but the book says no constraint without a pre-release does", c, preRelease)
		}
	}

	named := mustConstraint(t, ">=1.0.0-0 <2.0.0")
	cases := []struct {
		tag     string
		matches bool
		why     string
	}{
		{"1.3.0-rc.1", true, "the book's example pre-release"},
		{"1.0.0-0", true, "the lower bound itself"},
		{"1.0.0-alpha", true, "every pre-release of 1.0.0 sorts at or above 1.0.0-0"},
		{"1.0.0", true, "releases in range still match"},
		{"1.9.9", true, "releases in range still match"},
		{"0.9.9", false, "below the range"},
		{"2.0.0-rc.1", true, "pre-releases of 2.0.0 sort below 2.0.0, so <2.0.0 admits them; <2.0.0-0 would not"},
		{"2.0.0", false, "the upper bound is exclusive"},
	}
	for _, tc := range cases {
		if got := named.Check(mustVersion(t, tc.tag)); got != tc.matches {
			t.Errorf("%s: \">=1.0.0-0 <2.0.0\" matches = %v, want %v (%s)", tc.tag, got, tc.matches, tc.why)
		}
	}

	// 1.0.0-0 is the lowest possible pre-release of 1.0.0: it sorts below
	// every other pre-release of 1.0.0, and above every 0.x release.
	lowest := mustVersion(t, "1.0.0-0")
	for _, tag := range []string{"1.0.0-1", "1.0.0-alpha", "1.0.0-rc.1", "1.0.0"} {
		if !lowest.LessThan(mustVersion(t, tag)) {
			t.Errorf("1.0.0-0 should sort below %s", tag)
		}
	}
	if !mustVersion(t, "0.99.99").LessThan(lowest) {
		t.Error("1.0.0-0 should sort above every 0.x release")
	}
}

var semverRequire = regexp.MustCompile(`(?m)^\s*(?:require\s+)?github\.com/Masterminds/semver/v3\s+(v\S+)`)

// TestSemverVersionMatchesKargo pins this module's Masterminds/semver version
// to Kargo's own, so the result above stays a statement about Kargo rather
// than about whatever version happens to be pinned here. CI fetches Kargo's
// go.mod at the release tag under test and passes it in KARGO_GO_MOD.
func TestSemverVersionMatchesKargo(t *testing.T) {
	kargoGoMod := os.Getenv("KARGO_GO_MOD")
	if kargoGoMod == "" {
		t.Skip("KARGO_GO_MOD not set; see ../README.md for how to point this at Kargo's go.mod")
	}
	kargoVersion := requiredSemverVersion(t, kargoGoMod)
	localVersion := requiredSemverVersion(t, "go.mod")
	if kargoVersion != localVersion {
		t.Errorf("Masterminds/semver/v3 is %s here but %s in Kargo's go.mod (%s); "+
			"bump this module so the test still describes Kargo's behavior",
			localVersion, kargoVersion, kargoGoMod)
	}
}

func requiredSemverVersion(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	m := semverRequire.FindSubmatch(data)
	if m == nil {
		t.Fatalf("%s has no github.com/Masterminds/semver/v3 requirement", path)
	}
	return string(m[1])
}
