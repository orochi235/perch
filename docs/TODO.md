# TODO

## An upgrade doesn't say what it broke in `menubar/Sources/`

Every `perch build` copies the runtime into `menubar/Generated/` beside the code it generates
(`internal/backend/swiftappkit/emit.go`), so the generator and runtime can't disagree inside one
build. The boundary with code perch doesn't own can: hand-written Swift in `menubar/Sources/`
calling runtime types, and apps linking `PerchKit` through `Package.swift`, may use a runtime API
that has since changed. A clean-project build fixture against an installed perch would cover it,
and needs `swiftc`. (filed 2026-11-15 from automated review)

## The Homebrew perch doesn't name itself in what it emits

`main.swift`'s header names the release that emitted it, which perch knows from
`go install perch@vX.Y.Z` or from `-X main.version=vX.Y.Z`. The formula builds a source archive,
which records no version, so its `std_go_args` in `homebrew-tap` has to pass
`-X main.version=v#{version}` in the release that ships this. Until then its output has the
header without a version.

## An onboarding skill, to ship in this repo

It picks the command to watch, drafts the status rules, runs `perch shape`, `perch run` and
`perch install`, and stops at whether to extend in `menubar/Sources/`. Scaffolding stays in
`perch init`, not in the skill. (moved from the handoff of 2026-11-19)

## Embed mode is designed, not built

[The design](superpowers/specs/2026-10-07-embed-design.md). Asked for by the brent session; brent is
its first consumer. (moved from the handoff of 2026-11-19)

## The second template spec is not written

Code-backed built-ins, and a `services` built-in that combines several services' state with one-click
Start/Stop for all of them. (moved from the handoff of 2026-11-19)

## A guarded separator is still not accepted

`{separator: true, when: …}`: add only if collapsing doesn't cover a real case. (moved from the handoff
of 2026-11-19)

## The hotkey has not been checked with a real keystroke

The gated test for `app.hotkey` presses it from code; a real keystroke has not been checked by hand.
(moved from the handoff of 2026-11-19)

## reviewplex is the last widget not on perch

`~/src/pw/reviewplex`, Point Wild. (moved from the handoff of 2026-11-19)

## `app.sign:` in onto and slopboard names an identity only one Mac has

The identity exists only in the maintainer's Mac keychain. (moved from the handoff of 2026-11-19)
