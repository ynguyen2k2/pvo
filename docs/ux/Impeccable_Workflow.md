# Impeccable adoption — proposed development workflow

Official sources: https://impeccable.style/docs/ ; https://impeccable.style/docs/context/ ; https://impeccable.style/slop/ (consulted 2026-12-15).

This candidate applies published guidance manually. The Impeccable package, commands and detector were not executed in this environment. Browser tests use Chromium/Playwright. Install locally in the PVO repository, not as a production dependency:

```sh
npx impeccable install
```

Select Codex and project-local installation. Review installer changes before committing. Copy PRODUCT.md and DESIGN.md to repo root; copy the proposed surface brief into .impeccable/surfaces/. These are seeds; use the tool to refresh actual generated metadata.

In Codex, use `$impeccable` commands:
- `$impeccable init` — review project context (do not rewrite approved requirements).
- `$impeccable critique` the library, quick capture and meaning editor.
- `$impeccable distill` the library without removing required controls.
- `$impeccable typeset` linguistic content and supporting metadata.
- `$impeccable adapt` mobile workflows and focus behavior.
- `$impeccable harden` loading, empty, errors, stale plans and unknown outcomes.
- `$impeccable polish` final UI; `$impeccable audit` production accessibility and usability.
- `$impeccable document` once React components exist to record actual design tokens.

Run `npx impeccable detect frontend/src/` once the frontend exists, and `npx impeccable detect http://localhost:5173` on the running app. Review findings, then run existing acceptance tests; never change approved contracts to satisfy a style heuristic. No new production dependency, no generated metadata claimed, no detector score claimed.
