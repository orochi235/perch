# Handoff

Branch `main`, 2026-12-18. Nothing is in flight.

Asked for, word for word (2026-12-18): "let's ingest all of the skulkr questions that came up. answer as many as you can
without me". On the two questions put back to Mike (zoom range, mirrored shortcuts): "your call".

Number it moves: defects awaiting a ruling, read with
`node ~/src/skulkr/bin/skulkr.mjs question ls --tenant perch`. It was 62 and is now none.

## Done

- perch is on skulkr, with priorities Mike agreed to (`skulkr priority ls` lists them).
- Every waiting defect has a ruling, with its reason or direction, in `.skulkr/scour/rulings.jsonl`.

## Decisions to know

- A `fix` ruling also queues its area for a fix run. `skulkr fix ls --tenant perch` shows the queue. No drain was
  started: it spends money, so it waits for Mike to ask.
- `schema` D16 must land with or after `spec` D5 (zoom must include 1.0), or the editor refuses what the build accepts.
- A ruling `filed` in "scour <area> <id>" is a duplicate. If that other defect's fix fails or is dropped, the duplicate
  is open again too.

## Next

Nothing until Mike starts the fix queue. After it runs, check the areas with duplicates first.
