import PyPDF2

try:
    with open(r'd:\Coding\AntiGravity\kethaka-interview\Assessment for 21c care Software Engineer.pdf', 'rb') as f:
        reader = PyPDF2.PdfReader(f)
        text = [page.extract_text() for page in reader.pages]
        
    with open(r'd:\Coding\AntiGravity\kethaka-interview\assessment_text.txt', 'w', encoding='utf-8') as f:
        f.write("\n".join(text))
    print("DONE extracting.")
except Exception as e:
    print(f"Error: {e}")
