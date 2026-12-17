# Backend CI and deployment boundary

The M0 verification workflow covers the Go backend and the production React authentication shell. Matching pushes on `main`, backend branches and `integration/codex-handoff` can trigger it once the workflow changes reach the remote branch. The standalone GitHub Pages prototype has its own workflow.

## Workflow

1. Check approved reference SQL, migration equivalence and API v1.1 baseline.
2. Validate OpenAPI independently and apply the Goose migrations to the disposable PostgreSQL 18 service.
3. Regenerate Go, sqlc and TypeScript outputs and check them against the tracked sources.
4. Build the React shell with its npm lockfile and compile and vet the backend with the toolchain requested by `backend/go.mod`.
5. Run the reference audit and race-enabled tests, including PostgreSQL form-history rollback and password reset.
6. Start the development binary on `127.0.0.1` and check `/healthz` and `/readyz`.
7. If all checks pass, upload the development binary and Go module files as a short-lived Actions artifact.

The CI PostgreSQL username/password are intentionally synthetic credentials for a disposable runner service. Real secrets must never be placed in Git, the workflow, or artifacts. No persistent database or external hosting is provisioned. A failed stage must be diagnosed rather than bypassed; the workflow does not mark any FR acceptance group complete. Generated interfaces are compiled but are not automatically wired to the handwritten handlers.

## Release boundary

All five M0 acceptance groups remain open (FR-037, FR-053, FR-055, FR-056, FR-057). The API is currently development-only and its domain mutations remain disabled. Before a persistent deployment, finish approved M0 verification including security, database roles, durable revision/receipt handling, recovery, benchmarks and hosting/cost review. The backend needs a separate running Go/PostgreSQL host; do not expose the development listener, disable cookie security, deploy a real database to an ephemeral runner, or treat GitHub Pages as API hosting.
