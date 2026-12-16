## 1. Localized resources

- [ ] 1.1 Translate the Korean web catalog and notification, Android, and email resources. Verify with `make i18n-status` and `make i18n-check`.
- [ ] 1.2 Register Korean and wire localized delivery resources. Verify with `npm test -- i18n`, mail tests, and Android resource checks.

## 2. Date, time, and quick add

- [ ] 2.1 Verify Korean date and time rendering through browser and explicit locale selection.
- [ ] 2.2 Add Korean phrases and parser parity fixtures. Verify with `npm test -- nlp` and `go test ./internal/quickadd/`.

## 3. Release checks

- [ ] 3.1 Document the upstream update workflow and run `make docs` and `make docs-check`.
- [ ] 3.2 Run `npm test`, `npm run build` in web, `go test ./...`, and `make check`. Capture light and dark previews at 1280 and 390 px.
