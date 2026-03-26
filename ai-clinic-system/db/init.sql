CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE patients (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    full_name VARCHAR(255) NOT NULL,
    dob DATE,
    contact_number VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE visits (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    patient_id UUID REFERENCES patients(id) ON DELETE CASCADE,
    visit_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    raw_input TEXT NOT NULL,
    consultation_fee DECIMAL(10,2) NOT NULL DEFAULT 100.00
);

CREATE TABLE drug_catalog (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    drug_name VARCHAR(255) UNIQUE NOT NULL,
    unit_price DECIMAL(10,2) NOT NULL
);

CREATE TABLE lab_test_catalog (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    test_name VARCHAR(255) UNIQUE NOT NULL,
    price DECIMAL(10,2) NOT NULL
);

CREATE TABLE visit_prescriptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    visit_id UUID REFERENCES visits(id) ON DELETE CASCADE,
    drug_name VARCHAR(255) NOT NULL,
    dosage VARCHAR(100),
    duration VARCHAR(100),
    frequency VARCHAR(100),
    quantity INTEGER DEFAULT 1,
    cost DECIMAL(10,2) DEFAULT 0.00
);

CREATE TABLE visit_lab_tests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    visit_id UUID REFERENCES visits(id) ON DELETE CASCADE,
    test_name VARCHAR(255) NOT NULL,
    reason VARCHAR(255),
    cost DECIMAL(10,2) DEFAULT 0.00
);

CREATE TABLE visit_observations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    visit_id UUID REFERENCES visits(id) ON DELETE CASCADE,
    observation TEXT NOT NULL
);

CREATE TABLE visit_bills (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    visit_id UUID REFERENCES visits(id) ON DELETE CASCADE,
    consultation_fee DECIMAL(10,2) NOT NULL,
    drugs_total DECIMAL(10,2) NOT NULL,
    lab_tests_total DECIMAL(10,2) NOT NULL,
    grand_total DECIMAL(10,2) NOT NULL,
    generated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Seed Data
INSERT INTO patients (full_name, dob, contact_number) VALUES 
('John Doe', '1985-05-15', '555-0101'),
('Jane Smith', '1990-08-22', '555-0102');

INSERT INTO drug_catalog (drug_name, unit_price) VALUES 
('Amoxicillin', 15.00),
('Paracetamol', 5.00),
('Ibuprofen', 8.00),
('Lisinopril', 25.00);

INSERT INTO lab_test_catalog (test_name, price) VALUES 
('Complete Blood Count (CBC)', 50.00),
('Lipid Panel', 75.00),
('Fasting Blood Sugar', 20.00),
('Chest X-Ray', 100.00);
