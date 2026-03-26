# AI-Powered Unified Clinic Notes & Billing System

This repository contains the complete solution for the AI-Powered Clinic Notes & Billing System.

## Architecture

The system is built as a complete full-stack application leveraging the following technologies:
- **Backend:** Golang (Gin framework) for robust, high-performance API handling.
- **Frontend:** React + TypeScript + Vite, featuring a responsive, dynamic UI with glassmorphism and modern aesthetics.
- **Database:** PostgreSQL for reliable, structured clinical data storage.
- **AI/NLP Agent:** OpenAI GPT-3.5-Turbo for intelligent medical text classification and structured data extraction.
- **Deployment:** Docker & Docker Compose for effortless local setup.

## Project Structure

- `/backend` - Go application. Contains separate modules for API routing, DB interactions, and OpenAI LLM parsing.
- `/frontend` - React application. Includes the Unified Input screen with voice dictation (Web Speech API).
- `/db` - SQL initialization commands, establishing `patients`, `visits`, `prescriptions`, `lab_tests`, `observations`, and `visit_bills` schemas.
- `/docs` - System design and architecture detailed documentation.

## Features Implemented

1. **Unified Interface:** A single screen supporting typing or voice dictation directly into the app.
2. **AI Classification:** Real-time extraction of Prescriptions (drug name, dosage, frequency, quantity), Lab Tests (test, reason), and Clinical Observations using LLM.
3. **Automated Billing:** Automatically tallies consultation fees, pharmacy costs, and laboratory fees into a comprehensive generated bill.
4. **Structured DB Storage:** Normalised PostgreSQL entity tables.
5. **Printable Output:** Specially styled CSS for printing structured layout notes, prescriptions, and invoice. 

## Documentation

Detailed architectural notes and database explanations are located in the `/docs` folder:
- [System Design](./docs/system_design.md)
- [Architecture Details](./docs/architecture.md)

---

## Setup & Run Instructions

### Prerequisites
- Docker and Docker Compose installed.
- (Optional but recommended) An OpenAI API Key for full AI functionality. If not provided, the frontend will transparently fall back to mock data demonstration mode to show parsing works.

### Step 1: Start the services
The easiest way to run the entire backend + database is via Docker Compose:

```bash
# Provide your OpenAI API Key (optional but required for live AI parsing)
export OPENAI_API_KEY="sk-your-key-here"

# Start the PostgreSQL DB and Golang Backend API
docker-compose up --build -d
```
*Note: The backend will be available on `http://localhost:8080`. PostgreSQL on `5432`.*

### Step 2: Start the Frontend
In a new terminal, navigate to the frontend directory:

```bash
cd frontend
npm install
npm run dev
```
*Note: The frontend will generally be accessible at `http://localhost:5173`.*

### Step 3: Usage
1. Open your browser to the local frontend URL.
2. Type or speak using the Microphone button: e.g., "Patient presents with headache. Prescribe Paracetamol 500mg twice daily for 5 days. Run a Complete Blood Count."
3. Click **Generate Structured Report & Bill**.
4. The backend will query the LLM to structure the note, insert everything into PostgreSQL, and respond with the final generated bill and reports.
5. You can click **Print Report** from the UI.
