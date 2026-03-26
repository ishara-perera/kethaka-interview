package models

import "time"

type Patient struct {
	ID            string    `json:"id"`
	FullName      string    `json:"full_name"`
	DOB           string    `json:"dob"`
	ContactNumber string    `json:"contact_number"`
	CreatedAt     time.Time `json:"created_at"`
}

type Visit struct {
	ID              string    `json:"id"`
	PatientID       string    `json:"patient_id"`
	VisitDate       time.Time `json:"visit_date"`
	RawInput        string    `json:"raw_input"`
	ConsultationFee float64   `json:"consultation_fee"`
}

type Prescription struct {
	ID        string  `json:"id"`
	VisitID   string  `json:"visit_id"`
	DrugName  string  `json:"drug_name"`
	Dosage    string  `json:"dosage"`
	Duration  string  `json:"duration"`
	Frequency string  `json:"frequency"`
	Quantity  int     `json:"quantity"`
	Cost      float64 `json:"cost"`
}

type LabTest struct {
	ID       string  `json:"id"`
	VisitID  string  `json:"visit_id"`
	TestName string  `json:"test_name"`
	Reason   string  `json:"reason"`
	Cost     float64 `json:"cost"`
}

type Observation struct {
	ID          string `json:"id"`
	VisitID     string `json:"visit_id"`
	Observation string `json:"observation"`
}

type Bill struct {
	ID              string    `json:"id"`
	VisitID         string    `json:"visit_id"`
	ConsultationFee float64   `json:"consultation_fee"`
	DrugsTotal      float64   `json:"drugs_total"`
	LabTestsTotal   float64   `json:"lab_tests_total"`
	GrandTotal      float64   `json:"grand_total"`
	GeneratedAt     time.Time `json:"generated_at"`
}

// Structs for LLM Parsing
type LLMParsedData struct {
	Drugs        []LLMDrug        `json:"drugs"`
	LabTests     []LLMLabTest     `json:"lab_tests"`
	Observations []LLMObservation `json:"observations"`
}

type LLMDrug struct {
	Name      string `json:"name"`
	Dosage    string `json:"dosage"`
	Frequency string `json:"frequency"`
	Duration  string `json:"duration"`
	Quantity  int    `json:"quantity"`
}

type LLMLabTest struct {
	TestName string `json:"test_name"`
	Reason   string `json:"reason"`
}

type LLMObservation struct {
	Note string `json:"note"`
}

// Catalog items
type DrugCatalogItem struct {
	ID        string  `json:"id"`
	DrugName  string  `json:"drug_name"`
	UnitPrice float64 `json:"unit_price"`
}

type LabTestCatalogItem struct {
	ID       string  `json:"id"`
	TestName string  `json:"test_name"`
	Price    float64 `json:"price"`
}
