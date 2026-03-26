# System Design

## 1. Domain Entities & Database Design
The schema uses `UUID` identifiers for cross-system generation capabilities.

```mermaid
erDiagram
    PATIENTS ||--o{ VISITS : "has"
    VISITS ||--o{ VISIT_PRESCRIPTIONS : "contains"
    VISITS ||--o{ VISIT_LAB_TESTS : "contains"
    VISITS ||--o{ VISIT_OBSERVATIONS : "contains"
    VISITS ||--|| VISIT_BILLS : "generates"
    DRUG_CATALOG }o--|| VISIT_PRESCRIPTIONS : "prices"
    LAB_TEST_CATALOG }o--|| VISIT_LAB_TESTS : "prices"
```

### Table Specifics
1. **patients:** Demographics (`id`, `full_name`, `dob`).
2. **visits:** The core transaction tying all interactions to a specific date. Stores the `raw_input` text for auditing AI parsing accuracy.
3. **visit_prescriptions:** Stores dosage, frequency, and derived cost mapping from catalog arrays.
4. **visit_lab_tests:** Keeps justification (`reason`) mapped directly from physician notes.
5. **visit_observations:** Raw and interpreted clinical notes mapped line-by-line.
6. **visit_bills:** Summarizes and tallies the final integer amounts associated with transactions.

## 2. API Design & Routing

- `GET /api/v1/patients`: Standard REST endpoint loading current base records.
- `POST /api/v1/visits`: Accepts `patient_id` and unstructured clinical `raw_input`. Orchestrates extracting data using OpenAI models and calculates the bill automatically within a single synchronous pass.
- `GET /api/v1/visits/:id`: Returns normalized data structures matching the billing screen, allowing doctors to print the clinic report historically.

## 3. The Extraction Pipeline
1. Input string containing audio-to-text transcription arrives at backend.
2. The AI categorizes sections. (Drugs -> Array, Labs -> Array, Notes -> Array)
3. For every `Drug`, exact matching checks drug name against `DRUG_CATALOG` to attach specific integer unit prices for calculating grand total.
4. The transaction fails gracefully, maintaining atomicity at the DB boundary (using transactions `DB.BeginTx` ensures if billing fails, none of the split inputs commit).
