## Context

The generated source catalog uses English message IDs. The web loads translations separately. Android uses platform string resources and the hosted web engine. Quick add has two implementations with a shared vocabulary export and parity vectors.

## Goals / Non-Goals

Keep Korean artifacts replayable over upstream updates and preserve canonical task fields. Preserve mail and push transport, account authentication, and existing language behavior.

## Decisions

- Use the existing locale registry and `Intl` date and time formatting for Korean. Record Korean preference through the existing settings flow.
- Keep translated copy in locale-specific resources and keep integration edits confined to language dispatch. Store task dates and recurrence in their existing canonical formats.
- Prefer the shared vocabulary for Korean quick add. Implement Korean token forms in both parsers when the vocabulary cannot express their word order. Use shared vectors to verify parity and literal titles.
- Retain existing layout and controls. The new language option adds no header rows, task properties, primary sidebar destinations, scroll regions, or shortcuts.

## Risks / Trade-offs

Korean particles, omitted spaces, and date words inside titles can make matches ambiguous. Specify accepted forms in parity vectors and retain quoted literal handling. There is no data-model change and no new dependency. Resource size grows with the Korean catalogs, with the web catalog loaded through the existing split.
