# ADR-001: Adoption of Hexagonal Architecture

## Context
We are building an Event Ingestor that needs to support high-speed ingestion and swappable storage (Memory, Redis, SQL). The system requires flexibility to swap infrastructure components without modifying core business logic.

## Decision
We will adopt the **Ports and Adapters (Hexagonal)** architecture pattern.

## Consequences

### Positive
*   (+) **Decoupling**: The core domain logic is completely decoupled from external dependencies like HTTP handlers, Redis, or other storage mechanisms.
*   (+) **Testability**: Testing is faster and more reliable as we can use Fakes (in-memory implementations) for the "ports" (interfaces) instead of complex Mocks or actual infrastructure.

### Negative
*   (-) **Boilerplate**: There is an increased initial cost in setting up the folder structure (internal/adapter, internal/service, internal/domain) and defining interfaces.

## Compliance
*   All business logic must reside in `internal/domain` or `internal/service`.
*   Code in `internal/domain` and `internal/service` **MUST NOT** import packages from `cmd` or `internal/adapter`.
