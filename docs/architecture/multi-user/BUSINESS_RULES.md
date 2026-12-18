# Multi-user business rules

**Status: DESIGN PROPOSAL v0.1 — 2026-12-18.** Option B (personal accounts with sharing) selected by owner; subsequent detailed defaults are engineering proposals, not approval of a new schema, contract or implementation. Baseline: main 58731efe0e2323cac9d8194d8dc9d7055916f110. Preserve approved v1.1 and existing M0 gates until explicitly superseded.

| Proposal ID | Rule | Backlog links |
| --- | --- | --- |
| BR-MU-01 | Each account owns exactly one private personal workspace; no implicit access to other accounts. | MU-01, MU-03, MU-04 |
| BR-MU-02 | Invitation/operator provisioning initially; public signup, public directory and anonymous links are out of scope. Invitations are single-use, expiring and bound to intended recipient. | MU-02 |
| BR-MU-03 | Every personal resource is account-owned, including retired/erased identity reservations, custom taxonomy, history and operational artifacts. Server derives account from session, never client authority. | MU-03, MU-04, MU-05, MU-06 |
| BR-MU-04 | System catalogs are read-only to members; personal custom values and topics are private. Keep meaning/usage assignment and inherited/explicit/unspecified semantics. | MU-05, MU-13 |
| BR-MU-05 | No cross-account domain relationships, redirects, merges, origins, canonical forms or classification assignments except explicitly allowed global system values. Foreign IDs are not access grants. | MU-04, MU-05, MU-06 |
| BR-MU-06 | Owner publishes selected fields from owned active content to specific enabled registered recipients. Preview exact projection before commit; sharing is private by default. | MU-17, MU-18, MU-19 |
| BR-MU-07 | Recipient can read only the approved immutable published projection while the grant and publication are active; cannot edit, delete, reshare or access original private endpoints. | MU-18, MU-20 |
| BR-MU-08 | Private edits never update published content automatically. Republish creates a new version with explicit confirmation and atomic current-version switch; stale plans fail. | MU-19, MU-22 |
| BR-MU-09 | Revocation or account suspension denies subsequent authorized server reads. No persistent recipient cache, export or copy in initial scope. Already viewed or independently recorded content cannot be recalled. | MU-22 |
| BR-MU-10 | Source archive, soft delete, merge, erasure or account closure must invalidate affected publications/grants under the applicable approved lifecycle policy; erasure redacts retained derived content and backups are governed by restore policy. | MU-12, MU-22, MU-27 |
| BR-MU-11 | Initial sharing supports one item or an explicitly selected bundle of items; no automatic exposure of future collection membership. Persistent personal collections require separate semantics review. | MU-17, MU-23 |
| BR-MU-12 | Notes, original captures, source/media locators, private links, private history, learning history and custom labels are excluded by default; selected approved definitions/examples/labels need explicit disclosure. No automatic graph expansion. | MU-17, MU-19 |
| BR-MU-13 | Session, credentials, drafts, plans, receipts, jobs, exports, cursor state and caches cannot cross accounts. Recheck authority at final commit; unknown commit reconciles through same account. | MU-06, MU-07, MU-13 |
| BR-MU-14 | Operator provisions/disables accounts and runs recovery under audited least privilege; operator role is not normal access to private libraries. | MU-08, MU-11, MU-27 |
| BR-MU-15 | Account removal requires an approved erasure workflow; do not cascade-delete permanent identities or claim complete deletion while retention/backup obligations remain. | MU-12, MU-25, MU-27 |
| BR-MU-16 | Adaptive learning remains deferred; any future memory and exposure records remain private and account-scoped. | MU-16, ALR-01 |
| BR-MU-17 | No production release until tenant isolation, restore safety, auth, transaction/history and existing acceptance evidence are verified against the successor baseline. | MU-14, MU-15, MU-28 |

## Proposed defaults and open policies
Invite-based initial onboarding; an invited user becomes an account after credential setup; recipient lookup by exact known handle or invitation, no enumerable directory. Account username canonicalization and reservation policy require explicit migration review. A personal Library and derived Inbox never include received publications by default. Recipient display uses separate publication identifiers, not private UUIDs. Bundle sharing uses a selected set, not a dynamic collection. Account disable/revocation, backup retention and irreversible erasure are separate events. Expiry, notification delivery, invitation lifecycle, retention duration, profile fields and public onboarding are not approved; choose minimal limits during implementation design. No promises about screenshots or external copies. System owner/recipient roles are resource-relative, not elevated account roles.
