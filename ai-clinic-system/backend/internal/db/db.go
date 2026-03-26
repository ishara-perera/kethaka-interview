package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"ai-clinic-system/internal/models"
	_ "github.com/lib/pq"
)

type Database struct {
	db *sql.DB
}

func Connect(dsn string) (*Database, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	log.Println("Database connected.")
	return &Database{db: db}, nil
}

// GetPatients
func (d *Database) GetPatients() ([]models.Patient, error) {
	rows, err := d.db.Query("SELECT id, full_name, dob, contact_number, created_at FROM patients")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patients []models.Patient
	for rows.Next() {
		var p models.Patient
		if err := rows.Scan(&p.ID, &p.FullName, &p.DOB, &p.ContactNumber, &p.CreatedAt); err != nil {
			return nil, err
		}
		patients = append(patients, p)
	}
	return patients, nil
}

func (d *Database) CreateVisit(patientID string, rawInput string, fee float64) (string, error) {
	var visitID string
	err := d.db.QueryRow("INSERT INTO visits (patient_id, raw_input, consultation_fee) VALUES ($1, $2, $3) RETURNING id",
		patientID, rawInput, fee).Scan(&visitID)
	return visitID, err
}

func (d *Database) ProcessParsedData(ctx context.Context, visitID string, fee float64, data *models.LLMParsedData) (*models.Bill, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var drugsTotal float64 = 0
	var labsTotal float64 = 0

	// Insert Observations
	for _, obs := range data.Observations {
		_, err := tx.ExecContext(ctx, "INSERT INTO visit_observations (visit_id, observation) VALUES ($1, $2)", visitID, obs.Note)
		if err != nil {
			return nil, err
		}
	}

	// Insert Drugs
	for _, drug := range data.Drugs {
		// Lookup price
		var unitPrice float64
		err := tx.QueryRowContext(ctx, "SELECT unit_price FROM drug_catalog WHERE drug_name ILIKE $1", drug.Name).Scan(&unitPrice)
		if err == sql.ErrNoRows {
			unitPrice = 10.0 // Default fallback price if not in catalog
		} else if err != nil {
			return nil, err
		}
		
		cost := unitPrice * float64(drug.Quantity)
		if drug.Quantity == 0 {
			cost = unitPrice
			drug.Quantity = 1
		}
		drugsTotal += cost

		_, err = tx.ExecContext(ctx, "INSERT INTO visit_prescriptions (visit_id, drug_name, dosage, duration, frequency, quantity, cost) VALUES ($1, $2, $3, $4, $5, $6, $7)",
			visitID, drug.Name, drug.Dosage, drug.Duration, drug.Frequency, drug.Quantity, cost)
		if err != nil {
			return nil, err
		}
	}

	// Insert Lab Tests
	for _, lt := range data.LabTests {
		var price float64
		err := tx.QueryRowContext(ctx, "SELECT price FROM lab_test_catalog WHERE test_name ILIKE $1", lt.TestName).Scan(&price)
		if err == sql.ErrNoRows {
			price = 50.0 // Default fallback price
		} else if err != nil {
			return nil, err
		}
		
		labsTotal += price

		_, err = tx.ExecContext(ctx, "INSERT INTO visit_lab_tests (visit_id, test_name, reason, cost) VALUES ($1, $2, $3, $4)",
			visitID, lt.TestName, lt.Reason, price)
		if err != nil {
			return nil, err
		}
	}

	// Calculate and Create Bill
	grandTotal := fee + drugsTotal + labsTotal
	var billID string
	err = tx.QueryRowContext(ctx, `INSERT INTO visit_bills (visit_id, consultation_fee, drugs_total, lab_tests_total, grand_total) 
		VALUES ($1, $2, $3, $4, $5) RETURNING id`, visitID, fee, drugsTotal, labsTotal, grandTotal).Scan(&billID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &models.Bill{
		ID:              billID,
		VisitID:         visitID,
		ConsultationFee: fee,
		DrugsTotal:      drugsTotal,
		LabTestsTotal:   labsTotal,
		GrandTotal:      grandTotal,
	}, nil
}

type VisitDetails struct {
	Visit         models.Visit
	Patient       models.Patient
	Observations  []models.Observation
	Prescriptions []models.Prescription
	LabTests      []models.LabTest
	Bill          models.Bill
}

func (d *Database) GetVisitDetails(visitID string) (*VisitDetails, error) {
	var details VisitDetails
	
	// Get visit
	err := d.db.QueryRow("SELECT id, patient_id, visit_date, raw_input, consultation_fee FROM visits WHERE id=$1", visitID).
		Scan(&details.Visit.ID, &details.Visit.PatientID, &details.Visit.VisitDate, &details.Visit.RawInput, &details.Visit.ConsultationFee)
	if err != nil {
		return nil, fmt.Errorf("visit not found: %w", err)
	}

	// Get patient
	err = d.db.QueryRow("SELECT id, full_name, dob, contact_number FROM patients WHERE id=$1", details.Visit.PatientID).
		Scan(&details.Patient.ID, &details.Patient.FullName, &details.Patient.DOB, &details.Patient.ContactNumber)
	if err != nil {
		return nil, fmt.Errorf("patient not found: %w", err)
	}

	// Get observations
	oRows, _ := d.db.Query("SELECT id, observation FROM visit_observations WHERE visit_id=$1", visitID)
	defer oRows.Close()
	for oRows.Next() {
		var o models.Observation
		if err := oRows.Scan(&o.ID, &o.Observation); err == nil {
			details.Observations = append(details.Observations, o)
		}
	}

	// Get prescriptions
	pRows, _ := d.db.Query("SELECT id, drug_name, dosage, duration, frequency, quantity, cost FROM visit_prescriptions WHERE visit_id=$1", visitID)
	defer pRows.Close()
	for pRows.Next() {
		var p models.Prescription
		if err := pRows.Scan(&p.ID, &p.DrugName, &p.Dosage, &p.Duration, &p.Frequency, &p.Quantity, &p.Cost); err == nil {
			details.Prescriptions = append(details.Prescriptions, p)
		}
	}

	// Get lab tests
	lRows, _ := d.db.Query("SELECT id, test_name, reason, cost FROM visit_lab_tests WHERE visit_id=$1", visitID)
	defer lRows.Close()
	for lRows.Next() {
		var lt models.LabTest
		if err := lRows.Scan(&lt.ID, &lt.TestName, &lt.Reason, &lt.Cost); err == nil {
			details.LabTests = append(details.LabTests, lt)
		}
	}

	// Get bill
	err = d.db.QueryRow("SELECT id, consultation_fee, drugs_total, lab_tests_total, grand_total, generated_at FROM visit_bills WHERE visit_id=$1", visitID).
		Scan(&details.Bill.ID, &details.Bill.ConsultationFee, &details.Bill.DrugsTotal, &details.Bill.LabTestsTotal, &details.Bill.GrandTotal, &details.Bill.GeneratedAt)

	return &details, nil
}
