# PVO design system — seed for review

This is a manually authored design direction, not generated detector metadata. Refresh using Impeccable document after production components exist.

## Character
Quiet reference workspace; practical, precise and approachable. Use Operate for editors and search, Read for operator guide. No decorative hero, gradient, glass, gratuitous shadows or ornamental badge grids.

## Color
- Canvas #F5F7F8; surface #FFFFFF; sidebar #EDF1F2
- Primary text #202B35; secondary #52616E; border #DCE2E8
- Action #176B60; selected #E5F3EF; selected text #13594F
- Warning background #FFF5E9 and text #754215; destructive #A32C37
Use accent for action, current selection and focus, not each classification value. Pair status with words. Document remaining component-specific colors during implementation.

## Typography
System UI sans-serif, fallback Segoe UI. Main expression 34px (mobile 28px), page heading 26px (mobile 23px), section 19px, body 15–16px, supporting text 13–14px. Use sentence case, clear hierarchy, readable line lengths and natural text wrapping. No font download dependency.

## Layout and components
Desktop: navigation, search/results and item detail within shared workspace; use dividers and open rows rather than a card per field. Mobile and compact screens: list to detail with back preserving search query; keep capture reachable. Filters collapse. Context selection is visually explicit. Classification is a two-column label/value structure with plain text values and explicit state. Use 4–8px corner radii for controls, 8px workspace, dialog radius 12px; section spacing 18–24px, compact rows 8–12px. Keep one global primary capture action. Visible input labels, clear focus, approximately 44px mobile control targets and reduced-motion support. No status-only or color-only feedback. Preserve whitespace and text semantics of linguistic data.

## Verification gates
Run actual Impeccable audit/detector and review findings in context; do not treat detector as a conformance guarantee. Full WCAG 2.2 AA audit, keyboard/focus restoration, Safari/real device, production error states, contract and release checks pending.

Batch capture uses the existing modal, an explicit Single / Multiple sentences choice, labeled multiline text input and live line count. Show duplicate choices and saved/pending results plainly. Inbox uses the flat library row pattern, not a separate card-heavy dashboard.


## v0.12 — Batch language selection
One required shared language per batch, default English; each row retains that language through preview, duplicate resolution, save and resume. Match candidates only within the selected language. Display saved language in Inbox and item detail. Single capture shares the selector. Production uses stable language IDs from GET /catalog and existing capture request schemas; the approved seed currently contains only English. Japanese and Vietnamese are demo options, proposed additive catalog seeds before multilingual release, not yet approved or deployed. No database structure or API contract change for language selection. Mixed-language batches can be split into separate batches; no automatic detection.
