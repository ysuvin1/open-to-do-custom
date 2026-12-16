## Why

Korean speakers need to read OpenTodo and enter task dates in Korean on web and Android. This custom-branch change extends the community language work in the roadmap entry for `more-languages`.

## What Changes

- Add a complete Korean interface catalog and expose 한국어 in language settings.
- Localize PWA notification text, Android resources, and email templates.
- Recognize Korean quick-add phrases and format dates and times through the selected locale.
- Document the update and verification workflow for the custom branch.

## Capabilities

### Modified Capabilities

- `localization`: Korean language selection, rendering, and delivery text.
- `natural-language-capture`: Korean date, time, repeat, reminder, and deadline phrases.

## Impact

Changes are limited to locale resources, locale registration, and parser support. MCP, API contracts, OAuth, database schema, notification delivery, GitHub publishing, and NAS deployment are out of scope.
