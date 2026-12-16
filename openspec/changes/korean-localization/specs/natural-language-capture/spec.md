## ADDED Requirements

### Requirement: Korean natural-language input

Quick add SHALL recognize documented Korean relative days, weekdays, month dates, clock times, repeat phrases, reminders, and deadlines when Korean parsing is enabled. The web parser SHALL run offline. Web and Go SHALL produce equivalent canonical values so the resulting tasks converge using the existing sync format.

#### Scenario: Parse a Korean date and time

- **WHEN** a user with Korean parsing enabled enters `회의 내일 오후 3시`
- **THEN** the task title is `회의` and its planned time is 15:00 tomorrow

#### Scenario: Preserve quoted title text

- **WHEN** the date word in `"내일" 회의` is quoted
- **THEN** quick add keeps it in the title without setting a planned date from that word
