## ADDED Requirements

### Requirement: Korean locale

The application SHALL offer 한국어, render its web catalog and localized date and time text, and use Korean resources for supported Android shell, PWA notification, and email text when their existing language selection resolves to Korean. Cached Korean web resources SHALL work offline. The language preference SHALL converge through its existing sync path.

#### Scenario: Use a Korean device or explicit preference

- **WHEN** the user selects Korean or system language resolution selects Korean
- **THEN** the web interface uses Korean messages and Korean date and time formatting

#### Scenario: Use Korean delivery resources

- **WHEN** an existing Android string, PWA notification, or email template is rendered in Korean
- **THEN** it uses Korean text with the original substitutions and delivery behavior
