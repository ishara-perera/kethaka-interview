import React, { useState, useEffect, useRef } from 'react';
import './index.css';

// Types
interface ParsedData {
  drugs: Array<{ name: string; dosage: string; frequency: string; duration: string; quantity: number }>;
  lab_tests: Array<{ test_name: string; reason: string }>;
  observations: Array<{ note: string }>;
}

interface Bill {
  consultation_fee: number;
  drugs_total: number;
  lab_tests_total: number;
  grand_total: number;
}

interface VisitResponse {
  message: string;
  visit_id: string;
  bill: Bill;
  parsed_data: ParsedData;
}

function App() {
  const [text, setText] = useState('');
  const [isRecording, setIsRecording] = useState(false);
  const [isProcessing, setIsProcessing] = useState(false);
  const [result, setResult] = useState<VisitResponse | null>(null);
  const [error, setError] = useState('');
  
  const recognitionRef = useRef<any>(null);

  useEffect(() => {
    // Web Speech API initialization
    const SpeechRecognition = (window as any).SpeechRecognition || (window as any).webkitSpeechRecognition;
    if (SpeechRecognition) {
      const recognition = new SpeechRecognition();
      recognition.continuous = true;
      recognition.interimResults = true;
      recognition.lang = 'en-US';

      recognition.onresult = (event: any) => {
        let currentTranscript = '';
        for (let i = event.resultIndex; i < event.results.length; ++i) {
          if (event.results[i].isFinal) {
            currentTranscript += event.results[i][0].transcript;
          }
        }
        if (currentTranscript) {
          setText((prev) => prev + (prev ? ' ' : '') + currentTranscript);
        }
      };

      recognition.onerror = (event: any) => {
        console.error('Speech recognition error', event.error);
        setIsRecording(false);
      };

      recognition.onend = () => {
        setIsRecording(false);
      };

      recognitionRef.current = recognition;
    }
  }, []);

  const toggleRecording = () => {
    if (isRecording) {
      recognitionRef.current?.stop();
    } else {
      if (!recognitionRef.current) {
        alert("Speech Recognition API is not supported in this browser.");
        return;
      }
      recognitionRef.current.start();
      setIsRecording(true);
    }
  };

  const processNotes = async () => {
    if (!text.trim()) {
      setError("Please enter clinic notes first.");
      return;
    }
    
    setIsProcessing(true);
    setError('');
    
    try {
      const response = await fetch('http://localhost:8080/api/v1/visits', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          patient_id: 'e6945039-4467-4d76-8809-54d19335a964', // Dummy UUID, normally selected from a patient list
          raw_input: text,
          consultation_fee: 100.00
        }),
      });

      if (!response.ok) {
        throw new Error(`Server returned ${response.statusText}`);
      }

      const data = await response.json();
      setResult(data);
    } catch (err: any) {
      setError(err.message || "Failed to connect to the server. Is it running?");
      
      // Mock result for demonstration if server is not available
      console.log("Using mock data for demonstration");
      setResult({
        message: "Mock visit processed",
        visit_id: "mock-1234",
        bill: {
          consultation_fee: 100,
          drugs_total: 45.0,
          lab_tests_total: 75.0,
          grand_total: 220.0,
        },
        parsed_data: {
          drugs: [
             { name: "Amoxicillin", dosage: "500mg", frequency: "twice daily", duration: "7 days", quantity: 14 }
          ],
          lab_tests: [
             { test_name: "Complete Blood Count", reason: "Check for infection" }
          ],
          observations: [
             { note: text }
          ]
        }
      });
    } finally {
      setIsProcessing(false);
    }
  };

  const formatCurrency = (amount: number) => `$${amount.toFixed(2)}`;
  
  const resetForm = () => {
    setText('');
    setResult(null);
    setError('');
  };

  return (
    <div className="container">
      <nav className="no-print">
        <div className="logo">Nexus<span>Clinic</span></div>
        <div>
          <span style={{ color: "var(--text-secondary)", fontSize: "0.9rem" }}>Dr. Smith's Dashboard</span>
        </div>
      </nav>

      {!result ? (
        <div className="glass-panel animate-fade-in no-print">
          <h1>Unified Consultation</h1>
          <p style={{ color: "var(--text-secondary)", marginBottom: "1.5rem" }}>
            Dictate or type patient observations, prescriptions, and lab tests below. Our AI clinical assistant will automatically classify and structure the information.
          </p>

          <div style={{ position: "relative", marginBottom: "2rem" }}>
            <textarea
              className="unified-input"
              placeholder="e.g. Patient presents with high fever. Prescribe Amoxicillin 500mg twice daily for 5 days. We need a Complete Blood Count test."
              value={text}
              onChange={(e) => setText(e.target.value)}
            />
            
            <div style={{ position: "absolute", bottom: "1.5rem", right: "1.5rem", display: "flex", gap: "1rem" }}>
              <button 
                onClick={toggleRecording} 
                className={`voice-btn ${isRecording ? 'recording' : ''}`}
                title={isRecording ? "Stop Recording" : "Start Voice Dictation"}
              >
                {isRecording ? (
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><rect x="6" y="6" width="12" height="12" rx="2" ry="2" fill="currentColor"></rect></svg>
                ) : (
                  <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round"><path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"></path><path d="M19 10v2a7 7 0 0 1-14 0v-2"></path><line x1="12" x2="12" y1="19" y2="22"></line></svg>
                )}
              </button>
            </div>
          </div>

          {error && <div style={{ color: "var(--accent-danger)", marginBottom: "1rem", padding: "1rem", backgroundColor: "rgba(239, 68, 68, 0.1)", borderRadius: "8px", border: "1px solid rgba(239,68,68,0.3)" }}>{error} <br/><small>Showing demonstration module if backend offline.</small></div>}

          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <button 
              className="btn btn-primary" 
              onClick={processNotes} 
              disabled={isProcessing}
            >
              {isProcessing ? (
                <><span className="loader" style={{ marginRight: '0.5rem' }}></span> Processing AI...</>
              ) : (
                'Generate Structured Report & Bill'
              )}
            </button>
          </div>
        </div>
      ) : (
        <div className="glass-panel animate-fade-in">
          <div className="no-print" style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: "2rem" }}>
            <h2 style={{ margin: 0, color: "var(--accent-success)" }}>Processing Complete</h2>
            <div>
              <button className="btn btn-secondary" onClick={() => window.print()} style={{ marginRight: "1rem" }}>
                Print Report
              </button>
              <button className="btn btn-primary" onClick={resetForm}>
                New Patient
              </button>
            </div>
          </div>

          <div id="printable-area">
            <div style={{ textAlign: "center", marginBottom: "2rem", borderBottom: "2px solid #ccc", paddingBottom: "1rem" }}>
              <h1>Clinic Report & Bill</h1>
              <p>Reference: {result.visit_id}</p>
            </div>

            <div className="grid-layout">
              {/* Left Column: Clinical Notes & Prescriptions */}
              <div>
                <div className="section-title">
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M14.5 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7.5L14.5 2z"/><polyline points="14 2 14 8 20 8"/><path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/></svg>
                  <h3>Clinical Observations</h3>
                </div>
                {result.parsed_data?.observations?.map((obs, idx) => (
                  <p key={idx} style={{ marginBottom: "0.5rem" }}>• {obs.note}</p>
                ))}

                <div className="section-title" style={{ marginTop: "2rem" }}>
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M10.5 20.5 7 17l-5 5"/><path d="M14 6.5 10 2.5 4 8.5 4 12.5 4 4 6-6Z"/><path d="M14.5 19.5 21 13c1.1-1.1 1.1-2.9 0-4l-4-4c-1.1-1.1-2.9-1.1-4 0L6.5 11.5"/></svg>
                  <h3>Prescriptions</h3>
                </div>
                {result.parsed_data?.drugs && result.parsed_data.drugs.length > 0 ? (
                  <table className="data-table">
                    <thead>
                      <tr>
                        <th>Drug</th>
                        <th>Dosage</th>
                        <th>Sig / Duration</th>
                        <th>Qty</th>
                      </tr>
                    </thead>
                    <tbody>
                      {result.parsed_data.drugs.map((d, i) => (
                        <tr key={i}>
                          <td style={{ fontWeight: "600" }}>{d.name}</td>
                          <td>{d.dosage}</td>
                          <td>{d.frequency} x {d.duration}</td>
                          <td>{d.quantity}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                ) : <p>No prescriptions noted.</p>}
              </div>

              {/* Right Column: Labs & Billing */}
              <div>
                <div className="section-title">
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M9 2v2"/><path d="M15 2v2"/><path d="M4 14a2 2 0 0 1 2-2h12a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-4z"/><path d="M12 12A4 4 0 0 0 8 16"/><path d="M16 16a4 4 0 0 0-4-4"/><path d="M12 4v4"/></svg>
                  <h3>Lab Requests</h3>
                </div>
                {result.parsed_data?.lab_tests && result.parsed_data.lab_tests.length > 0 ? (
                  <ul style={{ paddingLeft: "1.5rem" }}>
                    {result.parsed_data.lab_tests.map((lt, i) => (
                      <li key={i} style={{ marginBottom: "0.5rem" }}>
                        <strong>{lt.test_name}</strong> - Reason: {lt.reason}
                      </li>
                    ))}
                  </ul>
                ) : <p>No lab tests noted.</p>}

                <div className="section-title" style={{ marginTop: "2rem" }}>
                  <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><rect width="16" height="20" x="4" y="2" rx="2"/><line x1="8" x2="16" y1="6" y2="6"/><line x1="16" x2="16" y1="14" y2="14.01"/><line x1="12" x2="12" y1="14" y2="14.01"/><line x1="8" x2="8" y1="14" y2="14.01"/><line x1="16" x2="16" y1="10" y2="10.01"/><line x1="12" x2="12" y1="10" y2="10.01"/><line x1="8" x2="8" y1="10" y2="10.01"/></svg>
                  <h3>Patient Invoice</h3>
                </div>
                
                <div className="summary-card">
                  <div className="summary-row">
                    <span>Consultation Fee</span>
                    <span>{formatCurrency(result.bill.consultation_fee)}</span>
                  </div>
                  <div className="summary-row">
                    <span>Pharmacy Total</span>
                    <span>{formatCurrency(result.bill.drugs_total)}</span>
                  </div>
                  <div className="summary-row">
                    <span>Laboratory Total</span>
                    <span>{formatCurrency(result.bill.lab_tests_total)}</span>
                  </div>
                  <div className="summary-row summary-total">
                    <span>Grand Total</span>
                    <span>{formatCurrency(result.bill.grand_total)}</span>
                  </div>
                </div>
                <p style={{ textAlign: "center", fontSize: "0.85rem", marginTop: "1rem", color: "var(--text-secondary)" }}>Thank you for visiting Nexus Clinic.</p>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}

export default App;
