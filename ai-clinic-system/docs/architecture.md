# Architecture Diagram & Details

The AI-Powered Unified Clinic Notes & Billing System leverages a modular architecture combining modern stack techniques.

## Component Overview

### Frontend Layer (React + Vite + Typescript)
The presentation layer is cleanly separated and decoupled from business logic:
- A Single Page Application handling UI states (input -> loading -> read-only report).
- The use of browser `SpeechRecognition` API handles voice dictation smoothly out of the box. 
- Communicates directly to the backend through a stateless REST JSON API format conforming to strict JSON types.

### API Layer (Golang + Gin)
A high-performance controller mapping paths (like `/api/v1/visits`) to logic.
1. The endpoint validates input schemas structurally.
2. Coordinates external boundaries: LLM, DB.
3. Coordinates processing steps before finalizing HTTP responses.

### NLP Parsing Boundary
The boundary operates through an OpenAI SDK client requesting deterministic structured output. Using precise zero-shot system prompts (e.g., `You extract structured medical data from clinic notes...`), it isolates and cleans markdown to force pure strict JSON unmarshalling for clinical interpretation.

### Persistence Layer (PostgreSQL)
Normalization ensures data integrity:
- Base constraints ensuring foreign key cascade rules (e.g. if a visit is deleted, lab tests and prescriptions are cleared).
- Pre-set fallback catalogs (Drug and Lab item dictionaries) exist for the query layer to derive accurate billing statements.

## Architectural Choices & Rationale
- **Monorepo setup**: The codebase structure logically partitions into subfolders within a main context since this is a functional MVP requiring clarity. 
- **Decoupling AI Logic**: The `internal/llm/llm.go` client abstracts prompt-specific text engineering entirely away from API parsing, maintaining Solid design boundaries. 
- **Relational Integrity**: Chosen PostgreSQL for relational joins required between patient profiles, multiple visits, prescriptions lists, and aggregated financial items. Document stores like Mongo were rejected because of strict financial and medical requirements.
