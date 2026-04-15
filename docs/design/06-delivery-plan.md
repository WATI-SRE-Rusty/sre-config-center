# Config Center Delivery Plan

## Delivery Scope

This delivery plan covers the documentation restructure only.

## Milestones

1. rewrite `docs/design.md` into a short entry document
2. create `01-requirements.md`
3. create `02-architecture.md`
4. create `03-change-management.md`
5. create `04-security-and-operations.md`
6. create `05-api-and-data-model.md`
7. create `06-delivery-plan.md`
8. run consistency and link validation

## Dependencies

- current `docs/design.md`
- existing analysis notes in `docs/slack-config-request-analysis.md`
- approved documentation restructure spec

## Risks

- duplicated content survives the split
- security-sensitive behavior remains underspecified
- architecture and delivery sequencing get mixed together again
- future edits bypass the topic-specific docs and re-grow `docs/design.md`

## Mitigations

- assign one primary purpose per document
- keep the overview intentionally short
- centralize secret reveal protocol in the security document
- centralize versioning, rollback, and drift in the change management document
- use the overview as a navigation page rather than a catch-all design file

## Migration Strategy

- replace the old monolithic document with a concise index
- move topic detail into dedicated documents
- remove duplicated sections instead of maintaining both old and new copies
- use the final consistency pass to ensure legacy section titles are gone

## Open Questions

- whether `docs/architecture.excalidraw` remains the primary source for future architecture diagrams
- whether ADRs should be introduced later for individual control-plane decisions
- whether future implementation docs should live beside these design docs or under a separate RFC or ADR tree
