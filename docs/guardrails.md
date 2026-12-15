# Guardrails

Every correction becomes a check, so the same mistake cannot come back. Newest first.

| Date | Mistake class | Guard | Where | Proof it fires |
|---|---|---|---|---|
| 2026-12-15 | Several unrelated changes lumped into one commit (22 files for 13 screens) | Fails any commit touching more than 12 files unless its subject contains `[bulk]` | `scripts/check-commit-size.sh`, CI job `commits` | Run on the original commit `1e8eb9b`: exit 1, "touches 22 files (max 12)". Run on the rewritten history: exit 0. A 13-file commit passes with `[bulk]` and fails without. |
| 2026-12-15 | An in-app link points at a screen that does not exist (typo in `data-go`, `navigate()` or `href`) | Every link target in `src/app/screens/` must be a path registered in `src/app/routes.ts` | `frontend/scripts/check-app-links.mjs`, `npm run check:links`, CI `frontend` job | Planting `/app/libary` in two screens: exit 1, both files named. Clean tree: exit 0. |

## How to add one

1. Name the class of mistake, not the instance.
2. Prefer the highest rung: make it impossible in the code, then a type or lint rule, then a test, then a script, and prose last.
3. Put the mistake back and watch the guard fail, then remove it and watch it pass. Record that here.
