# Backend CI and deployment boundary

This branch adds the existing M0 backend foundation to the PVO repository without replacing the static frontend. `.github/workflows/backend-ci.yml` is a new candidate engineering workflow, not a production release. The existing front-end runtime remains the separate GitHub Pages prototype.

## Workflow

1. Check approved reference SQL, migration equivalence and API v1.1 baseline.
2. Validate the OpenAPI document independently and generate only Go interfaces and SQL adapters.
3. Compile and vet the backend with the toolchain requested by `backend/go.mod`.
4. Run Goose migrations and the reference audit on a disposable PostgreSQL 18 service.
5. Run race-enabled unit/integration tests and the explicit form-history rollback test.
6. Start the development binary on `127.0.0.1` and check `/healthz` and `/readyz`.
7. If all checks pass, upload the development binary plus the resolved Go module files as a short-lived Actions artifact. This is not a deployed server or a production dependency lock.

The CI PostgreSQL username/password are intentionally synthetic credentials for a disposable runner service. Real secrets must never be placed in Git, the workflow, or artifacts. No persistent database or external hosting is provisioned. A failed stage must be diagnosed rather than bypassed; the workflow does not mark any FR acceptance group complete. Generated interfaces are compiled but are not automatically wired to the handwritten handlers.

## Release boundary

All five M0 acceptance groups remain open (FR-037, FR-053, FR-055, FR-056, FR-057). The API is currently development-only and its domain mutations remain disabled. Before a persistent deployment, finish approved M0 verification including security, database roles, durable revision/receipt handling, recovery, benchmarks and hosting/cost review. The backend needs a separate running Go/PostgreSQL host; do not expose the development listener, disable cookie security, deploy a real database to an ephemeral runner, or treat GitHub Pages as API hosting.
