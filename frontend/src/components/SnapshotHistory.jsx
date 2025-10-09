import { useState, useEffect } from 'react';

/**
 * Component that displays the snapshot history for a selected host.
 * Allows users to select up to 2 snapshots for comparison.
 */
export default function SnapshotHistory({ selectedHost, onSnapshotSelect, selectedSnapshots }) {
  // Component state for snapshots data and loading states
  const [snapshots, setSnapshots] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Fetch snapshots when a host is selected
  useEffect(() => {
    if (!selectedHost) {
      setSnapshots([]);
      return;
    }

    const fetchSnapshots = async () => {
      try {
        setLoading(true);
        const response = await fetch(`/api/hosts/${encodeURIComponent(selectedHost)}/snapshots`);
        const data = await response.json();
        
        if (response.ok) {
          setSnapshots(data);
          setError('');
        } else {
          setError(data.error || 'Failed to fetch snapshots');
        }
      } catch (err) {
        setError('Network error');
      } finally {
        setLoading(false);
      }
    };

    fetchSnapshots();
  }, [selectedHost]);

  // Handle snapshot selection for comparison
  const handleSnapshotClick = (snapshot) => {
    onSnapshotSelect(snapshot);
  };

  if (!selectedHost) {
    return <div className="empty-state">Select a host to view snapshots</div>;
  }

  if (loading) return <div>Loading snapshots...</div>;
  if (error) return <div className="error">Error: {error}</div>;

  return (
    <div>
      {snapshots.length === 0 ? (
        <div className="empty-state">No snapshots found for this host.</div>
      ) : (
        <div className="snapshot-list">
          {snapshots.map((snapshot) => (
            <div 
              key={snapshot.id} 
              className={`snapshot-item ${
                selectedSnapshots.some(s => s.id === snapshot.id) ? 'selected' : ''
              }`}
              onClick={() => handleSnapshotClick(snapshot)}
            >
              <div className="snapshot-info">
                <strong>ID: {snapshot.id}</strong>
                <p>Timestamp: {new Date(snapshot.timestamp).toLocaleString()}</p>
                {snapshot.os && <p>OS: {snapshot.os}</p>}
              </div>
            </div>
          ))}
        </div>
      )}
      {selectedSnapshots.length === 2 && (
        <div className="diff-info">
          <p>Selected snapshots: {selectedSnapshots[0].id} and {selectedSnapshots[1].id}</p>
        </div>
      )}
    </div>
  );
}