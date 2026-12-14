# Architecture and product decisions

Store material decisions as append-only Architecture Decision Records (ADRs).

- File name: `ADR-NNNN-short-title.md`.
- Never rewrite history to make an old decision appear current; supersede it with a new ADR.
- Status: `proposed`, `accepted`, `rejected`, `superseded`, `deprecated`.
- Include context, considered options, decision, consequences, and links to affected requirements/tasks.
- A change to an approved PAD architectural baseline requires explicit project-owner approval.

## Project ADR index

- [ADR-0001: PAD baseline](ADR-0001-pad-baseline.md)
- [ADR-0002: полные артефакты проекта](ADR-0002-project-artifacts.md)
- [ADR-0003: Foundry — источник истины; Relay read-only, кроме GM item management](ADR-0003-foundry-authority-and-read-only-relay.md)
- [ADR-0004: Foundry ↔ Discord chat bridge (custom Relay, historical)](ADR-0004-foundry-discord-chat-bridge.md)
- [ADR-0005: ограниченные операции с предметами и сделки](ADR-0005-item-deals-and-bounded-relay-operations.md)
- [ADR-0006: адаптация к upstream Foundry REST API Relay 4.0.0](ADR-0006-upstream-relay-v4-integration.md)

`ADR-0001-template.md` — исходный шаблон записи, а не второе принятое решение с тем же id. Не использовать его metadata как реальный ADR.
