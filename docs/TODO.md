# TODO

## Generated Swift doesn't say which perch emitted it

Every `perch build` copies the runtime into `menubar/Generated/` beside the code it generates
(`internal/backend/swiftappkit/emit.go`), so the generator and runtime can't disagree inside one
build. What isn't versioned is the boundary with code perch doesn't own: hand-written Swift in
`menubar/Sources/` calling runtime types, and apps linking `PerchKit` through `Package.swift`. The
committed `Generated/` header names no perch version, so after an upgrade nothing tells a repo its
committed output came from an older generator, or that its `Sources/` used a runtime API that has
since changed. Stamping the version in the header means deciding how golden files
(`testdata/`) stay stable across releases; a clean-project build fixture against an installed perch
would cover the consumer side. (filed 2026-11-15 from automated review)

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
