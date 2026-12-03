# Changelog

All notable changes will be documented here.

## 0.1.2 - 2026-12-03

- Add model-first `Sync`, `SyncWithType`, `Detach`, `DetachAll` and `HasTag` shortcuts matching `Attach`.
- Keep bound operations and custom tag managers, selections and pivot stores unchanged.

## 0.1.1 - 2026-12-03

- Add model-bound tag operations using native primary keys and morph aliases.
- Document native tag relationships with eager loading and explicit related queries.
- Preserve custom tag models and pivot storage through bound operations.
- Correct the documentation for custom constructors and initial tag ordering.
- Update the Translatable Go dependency to v0.1.1.

## 0.1.0 - 2026-12-03

- Port translated tags, localized slugs, tag types, sorting and polymorphic assignments from Laravel Tags.
- Add typed custom models, configurable pivot storage and slug generation.
- Add native Laravel Go registration, forward-only migrations and composable owner filters.
- Integrate Translatable Go v0.1.0 with translation views, events and custom model mutators.
- Port the PHP documentation hierarchy with Go examples and documented behavior differences.
