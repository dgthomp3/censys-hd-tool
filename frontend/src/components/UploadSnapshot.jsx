import { useState } from 'react';

export default function UploadSnapshot({ onUploadSuccess }) {
  const [file, setFile] = useState(null);
  const [uploading, setUploading] = useState(false);
  const [message, setMessage] = useState('');

  const handleFileChange = (e) => {
    setFile(e.target.files[0]);
    setMessage('');
  };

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
      if (!jsonData.host || !jsonData.timestamp) {
        const filename = file.name;
        const match = filename.match(/host_([^_]+)_(.+)\.json$/);
        
        if (match) {
          const [, hostFromFile, timestampFromFile] = match;
          jsonData.host = jsonData.host || hostFromFile;
          jsonData.timestamp = jsonData.timestamp || timestampFromFile.replace(/-/g, ':').replace('T', 'T').replace('Z', 'Z');
        }
      }
      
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
        setFile(null);
        if (onUploadSuccess) onUploadSuccess();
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