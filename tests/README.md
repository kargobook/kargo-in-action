# Tests

Standalone verification programs, kept separate from the chapter examples so they can be re-run as Kargo and its dependencies move. They run in CI (the `semver-claim` job in [`.github/workflows/verify.yml`](../.github/workflows/verify.yml)), so a claim that stops holding turns the build red instead of printing a verdict nobody reads.

## `semver-constraints/`

Checks the claims chapter 4 makes about semantic version constraints, in section 4.1.1:

1. Each shorthand in table 4.1 (`^1.2.0`, `~1.2.0`, `1.2.x`, `^1.2.0 || ^2.0.0`) admits exactly the versions its explicit range admits.
2. A pre-release such as `1.3.0-rc.1` matches none of those constraints.
3. A constraint matches pre-releases only when it names one itself, as `>=1.0.0-0 <2.0.0` does, and `1.0.0-0` is the lowest possible pre-release of 1.0.0. The test also records that this range admits `2.0.0-rc.1`, because pre-releases of 2.0.0 sort below 2.0.0.

Kargo reads constraints with `github.com/Masterminds/semver/v3`, the library this test uses.

Run it:

```bash
cd semver-constraints
go test -v ./...
```

`TestSemverVersionMatchesKargo` keeps the result a statement about Kargo rather than about whatever version happens to be pinned here: it compares this module's `Masterminds/semver/v3` requirement against the one in Kargo's own `go.mod`. Point it at a copy of Kargo's `go.mod` to run it:

```bash
curl -fsSL -o /tmp/kargo-go.mod \
  https://raw.githubusercontent.com/akuity/kargo/v1.12.8/go.mod
KARGO_GO_MOD=/tmp/kargo-go.mod go test -count=1 -v ./...
```

Without `KARGO_GO_MOD` the test skips, so a local `go test` needs no network. CI always sets it, at the release tag the book is written against.
