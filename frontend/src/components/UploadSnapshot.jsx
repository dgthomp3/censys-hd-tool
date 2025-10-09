import { useState } from 'react';

/**
 * Component for uploading host snapshot JSON files.
 * Handles file validation, host/timestamp extraction, and API communication.
 */
export default function UploadSnapshot({ onUploadSuccess }) {
  // Component state for file upload process
  const [file, setFile] = useState(null);
  const [uploading, setUploading] = useState(false);
  const [message, setMessage] = useState('');

  // Handle file selection and clear previous messages
  const handleFileChange = (e) => {
    setFile(e.target.files[0]);
    setMessage('');
  };

  // Handle form submission and file upload
  const handleUpload = async (e) => {
    e.preventDefault();
    if (!file) {
      setMessage('Please select a file');
      return;
    }

    setUploading(true);
    setMessage('');

    try {
      const fileContent = await file.text();
      let jsonData = JSON.parse(fileContent);
      
      // Extract host and timestamp from filename
      // Expected format: host_{ip}_{timestamp}.json
      if (!jsonData.host || !jsonData.timestamp) {
        const filename = file.name;
        const match = filename.match(/host_([^_]+)_(.+)\.json$/);
        
        if (match) {
          const [, hostFromFile, timestampFromFile] = match;
          jsonData.host = jsonData.host || hostFromFile;
          // Convert filename timestamp format back to RFC3339
          jsonData.timestamp = jsonData.timestamp || timestampFromFile.replace(/-/g, ':').replace('T', 'T').replace('Z', 'Z');
        }
      }
      
      // Send snapshot data to backend API
      const response = await fetch('/api/snapshots', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(jsonData),
      });

      const result = await response.json();

      if (response.ok) {
        setMessage(`Success: ${result.message}`);
        setFile(null); // Clear file input
        if (onUploadSuccess) onUploadSuccess(); // Trigger parent refresh
      } else {
        setMessage(`Error: ${result.error}`);
      }
    } catch (error) {
      setMessage(`Error: ${error.message}`);
    } finally {
      setUploading(false);
    }
  };

  return (
    <div>
      <form onSubmit={handleUpload} className="upload-form">
        <div className="upload-row">
          <input
            type="file"
            accept=".json"
            onChange={handleFileChange}
            disabled={uploading}
            className="file-input"
          />
          <button 
            type="submit" 
            disabled={!file || uploading}
            className="upload-btn"
          >
            {uploading ? 'Uploading...' : 'Upload'}
          </button>
        </div>
      </form>
      {message && (
        <div className={`message ${
          message.startsWith('Success') ? 'success' : 'error'
        }`}>
          {message}
        </div>
      )}
    </div>
  );
}