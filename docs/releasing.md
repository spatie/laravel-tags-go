---
title: Releasing
weight: 91
---

Go modules are released by tagging a commit. No Go registry account, upload token or trusted publisher is needed. The module path is `github.com/spatie/laravel-tags-go`. Keep it unchanged for the `v0.1.x` series.

After CI is green on main, an authorized maintainer can run the Release workflow on main with version `v0.1.0`. Every later release must be the next `v0.1.x` patch. The workflow tests the exact commit, requires its green main CI run, checks existing tags, and creates the GitHub release and tag. Never retag or reuse a published version because Go proxies cache releases.

CI can also be dispatched manually when a push does not start a run. The release gate accepts push or manual CI runs for the exact main commit, not pull-request runs.

The policy also applies to breaking changes. Describe them in the changelog and docs even though the version only advances by a patch. The website's `v1` alias does not authorize a `v1.0.0` release.

After releasing, verify `go list -m github.com/spatie/laravel-tags-go@<version>` from outside the checkout, then compile a small consuming module. The public Go proxy and pkg.go.dev may take time to index a new release.
