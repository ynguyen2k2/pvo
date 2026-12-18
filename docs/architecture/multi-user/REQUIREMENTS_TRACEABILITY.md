# Approved requirements impact matrix

**MUA-10 review v0.2 — 2026-12-18.** Proposed successor baseline. No existing requirement, schema, API or acceptance result is superseded. Source baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110; design parent a5b96c2ee3aac4d48caf0420ecbdef1823846a18.

## Evidence and classification
Recovered the actual Markdown from the pinned repository archive `docs/baselines/PVO_Approved_Requirements_v1.0.zip` (blob b88a5bf4e26670594f5c5b09715f85f69cc24072), including RC-04, RC-05, RC-09, RC-10, business rules and RC-07 M0 acceptance headings. Also reviewed selected architecture and physical design passages from `PVO_System_Architecture_v1.0.zip` (blob e9da76d9a42351eca7313a6e0d5ccdf0419b438f). The archive was read using GitHub base64 retrieval and ZIP inflation; no archived file modified. Titles and FR phases below are from approved RC-04/05. Notes are proposed impact assessments, not rewritten approved requirements. K = retain existing requirement and relevant regression tests; S = preserve semantics but extend account-scope implementation/acceptance; R = material successor requirement/policy revision required. All rows remain binding until approved successor change. This is FR/NFR-level traceability, not a full reapproval of every ABR, AC or historical source finding.

## All 59 functional requirements
| Original ID | Phase | Approved title | Impact | Proposed delta / acceptance extension |
| --- | --- | --- | --- | --- |
| FR-001 | P0 | Create knowledge item | S | Private owner from session; identity/duplicate scope. |
| FR-002 | P0 | Open knowledge item | S | Private owner and descendants; separate publication DTO. |
| FR-003 | P0 | Edit and enrich item | S | Same-account refs, expected heads, no shared-source writes. |
| FR-004 | P0 | Manage knowledge types | S | Global type definitions; personal memberships. |
| FR-005 | P0 | Normalize and preserve capture | K | Keep original Unicode/normalization semantics; scope storage. |
| FR-006 | P0 | Resolve identity candidates | S | Same-account candidates before matching/limit. |
| FR-007 | P0 | Manage canonical and alternative forms | S | Preserve item/canonical integrity; scope duplicates and lineage. |
| FR-008 | P0 | Retrieve through forms | S | Owner-filtered form/item joins. |
| FR-009 | P0 | Manage meanings | S | Owned item and meaning identity. |
| FR-010 | P0 | Manage usages | S | Owned meaning/context. |
| FR-011 | P1 | Manage dependent lifecycle | S | Owner and dependent boundaries; publication dependencies invalidated. |
| FR-012 | P0 | Assign meaning classifications | S | Global or same-account values only; preserve cardinality. |
| FR-013 | P0 | Manage usage assignment states | S | Scoped ancestors; inheritance unchanged. |
| FR-014 | P0 | Inspect effective classifications | S | Scoped effective views; private labels protected. |
| FR-015 | P0 | Manage classification vocabulary | R | Replace global custom-label uniqueness with personal scope; reserve system labels. |
| FR-016 | P0 | Archive and reconcile vocabulary | S | Same-account custom references; protect system values and published dependencies. |
| FR-017 | P0 | Create typed relationships | S | Both endpoints and edge same account; existing types/cycles. |
| FR-018 | P0 | Edit and unlink relationships | S | Scope relationship and endpoint; keep history. |
| FR-019 | P0 | Navigate related knowledge | S | No foreign IDs/counts/cursors; no sharing edge. |
| FR-020 | P0 | Create or reuse examples in context | S | Same-owner identity candidates and links. |
| FR-021 | P0 | Manage example links and fragments | S | Scope context/fragment, origin and occurrence. |
| FR-022 | P1 | Promote embedded fragment | S | Private preview/commit; same-account lineage. |
| FR-023 | P1 | Manage sources and occurrences | S | Sources, endpoints, duplicate resolution account-bound. |
| FR-024 | P1 | Preserve external media references | S | Own locators only; no implicit publication. |
| FR-025 | P0 | Quick capture | S | Preserve minimum input; no mandatory sharing fields. |
| FR-026 | P0 | Detailed capture | S | All referenced records and plan/receipt owner-bound. |
| FR-027 | P1 | Assisted extraction | S | Private source/span, candidates and atomic commit. |
| FR-028 | P0 | Textual retrieval | S | Tenant predicate before match, rank, count and page. |
| FR-029 | P0 | Ranked lexical search | S | Scope exact/prefix/partial/fuzzy before ranking. |
| FR-030 | P0 | Multidimensional filtering | S | Same-context semantics unchanged; scope custom labels. |
| FR-031 | P0 | Present and navigate results | S | Account-bound cursors and result IDs; no received shares in Library. |
| FR-032 | P1 | Search archive and recovery scopes | S | Owner-only recovery; no erased data exposure. |
| FR-033 | P1 | Archive and unarchive | R | Define publication withdrawal/suspension and no automatic resurrection. |
| FR-034 | P1 | Soft-delete and recover | R | Invalidate shares; recover private content without auto-regrant. |
| FR-035 | P1 | Resolve merged identity | S | Same-account redirect; no redirect from publication into private content. |
| FR-036 | P1 | Permanently erase | R | Include publication versions, origins, plans/receipts/artifacts and restore treatment. |
| FR-037 | P0 | Record meaningful revisions | S | Account-scoped subjects, change sets and origins; global seed history explicit. |
| FR-038 | P1 | Inspect revision history | S | Owner-only retained history; recipient cannot traverse. |
| FR-039 | P1 | Compare revisions | S | Both revisions same authorized subject/account. |
| FR-040 | P1 | Restore eligible revision | S | Owner/lineage validation; no auto-publish/regrant or erased resurrection. |
| FR-041 | P1 | Inspect related change sets | S | Scope all associated revisions and metadata. |
| FR-042 | P1 | Prepare assisted merge | S | Same-account candidates and plan. |
| FR-043 | P1 | Reconcile content and semantic units | S | Preserve ownership and lineage; no cross-account merge. |
| FR-044 | P1 | Reconcile merge classifications | S | Scoped custom values; system rules retained. |
| FR-045 | P1 | Reconcile merge relationships | S | Same-owner endpoint migration and constraints. |
| FR-046 | P1 | Commit merge atomically | R | Withdraw affected publications atomically; explicit republish only. |
| FR-047 | P1 | Map external import | S | Map within account; no trust of supplied owner IDs. |
| FR-048 | P1 | Preview and resolve import | S | Owner-scoped staging, duplicate candidates and plans. |
| FR-049 | P1 | Commit selected import batch | S | Owner-bound commit/receipts and references. |
| FR-050 | P1 | Export complete native JSON | R | Define lossless per-account domain scope, global dependencies, exclusions for received shares. |
| FR-051 | P1 | Import native knowledge | R | Reject foreign stable-ID collisions without leaking; no implicit remap or cross-account ownership transfer. |
| FR-052 | P1 | Export selected knowledge | S | Own selection/dependencies; no recipient snapshot export. |
| FR-053 | P0 | Create and verify backup | R | Instance recovery preserves all accounts, roles, grants and erasure/revocation policy. |
| FR-054 | P1 | Restore full backup | R | Quarantine; verify ownership, epochs and revocations before reopening. |
| FR-055 | P0 | Authenticate access | R | Multiple accounts, onboarding and resource-level authorization; retain security controls. |
| FR-056 | P0 | Validate and report operation outcomes | S | Scoped validation/errors, receipt replay and final authorization. |
| FR-057 | P0 | Detect concurrent conflicts | S | Cross-account isolation plus same-account races; retain global write gate. |
| FR-058 | P0 | Maintain derived retrieval consistency | S | Scope projections, derived Inbox, cache invalidation and publication dependencies. |
| FR-059 | P0 | Report long-running operation progress | S | Owner-bound job status, progress and artifacts. |

Summary: {"S":48,"K":1,"R":10}; 33 P0, 26 P1 unchanged.

## All 33 non-functional requirements
| Original ID | Approved title | Impact | Proposed delta / acceptance extension |
| --- | --- | --- | --- |
| NFR-001 | Long-term capacity | R | Separate per-account and total dataset scales; preserve historical benchmark. |
| NFR-002 | Referential integrity | S | Composite ownership constraints and no cross-account refs. |
| NFR-003 | Atomic consistency | S | Atomic publication/grant changes and erasure; no partial batch. |
| NFR-004 | Modularity | K | Keep modular monolith and reusable domain services. |
| NFR-005 | Multilingual extensibility | K | Preserve Unicode and language/catalog semantics. |
| NFR-006 | AI independence | K | No external AI dependency. |
| NFR-007 | Versioned migrations | S | Expand/backfill/validate; verified original owner and global seeds. |
| NFR-008 | Backup and restoration | R | Multi-account roles, ownership and sharing reconciliation in quarantine. |
| NFR-009 | Automated verification | S | Add negative A/B/C tests and tenant-role fixtures. |
| NFR-010 | Diagnostics | S | Audit actor/scope without private text or secret tokens. |
| NFR-011 | Access protection | R | Multi-account server and DB authorization for every path. |
| NFR-012 | Interactive performance | R | Retain latency targets; extend concurrency and dataset benchmark pending reapproval. |
| NFR-013 | Low-friction capture | K | No extra capture input; account inferred from session. |
| NFR-014 | Documented interfaces | S | Versioned successor contract and tenant/scoping documentation. |
| NFR-015 | Proportionate complexity | R | Replace single-user premise; still avoid microservices/extra infrastructure. |
| NFR-016 | Free-tier-first cost | K | Retain zero-cost target, verify eligibility; no paid resources without approval. |
| NFR-017 | External-service independence | K | No mandatory paid third-party service. |
| NFR-018 | Resource-constrained operation | R | Existing e2-micro/1GB/1–2 sessions not proven for >10 accounts. |
| NFR-019 | Provider portability | K | Local install and portable exchange. |
| NFR-020 | Data portability | R | Define per-account native scope vs operator backup; no received share copy. |
| NFR-021 | Independent backup storage | S | Encrypted independent backup and separately retained revocation evidence policy. |
| NFR-022 | Measured growth | K | Measure before optimization or hosting changes. |
| NFR-023 | Secure communications and sessions | S | TLS/cookies/CSRF; reset and revoke scoped to target account. |
| NFR-024 | Benchmark protocol | R | Keep 1/2-session baseline; add staged multi-account tests. |
| NFR-025 | Bulk performance | S | Tenant-scoped jobs, representative dataset and existing targets. |
| NFR-026 | Recovery objectives | R | Keep RPO/RTO baseline; verify larger dataset and grant quarantine. |
| NFR-027 | Backup schedule and retention | R | Keep existing schedule pending reviewed erasure and revocation policy. |
| NFR-028 | Concurrency safety | S | Cross-account races; same-account expected heads and revoke/commit ordering. |
| NFR-029 | Responsive multi-device access | S | Account-isolated cache/drafts and multi-device session checks. |
| NFR-030 | Release performance validation | R | Rebenchmark new release baseline; no silent threshold relaxation. |
| NFR-031 | Bounded retrieval and operation feedback | S | Scoped pagination and jobs; no cross-account count or progress leakage. |
| NFR-032 | Sensitive data protection | R | Protect account identities, share content, audit, backups and exports. |
| NFR-033 | Self-hosting and local execution | K | Keep local and second-device access with HTTPS/auth. |

Summary: {"R":12,"S":12,"K":9}. New FR-MU/NFR-MU proposals remain in [functional requirements](FUNCTIONAL_REQUIREMENTS.md); they are not substitutes for existing IDs.

## Scope and ABR reconciliation
RC-09/10 explicitly define single user, owner/operator normally same person, and collaboration deferred. Option B changes this scope and requires a reviewed successor SRS/RC-09, actor model, authorization and acceptance matrix. Existing ABR-005 (ownership), 026 (permanent erasure), 030 (history retention/exchange), 046 (backup/restore), 048–054 (shared invariants) retain their obligations; extend rather than weaken. Preserve all existing 29-table and 71-operation mappings. SA-D06/PD-D08 global write gate is a binding baseline decision, not merely a performance bug; keep it until separately approved change and proof. See [decision register](DECISION_REGISTER.md), [M0 evidence review](M0_EVIDENCE_REVIEW.md) and [threat model](THREAT_MODEL.md).
