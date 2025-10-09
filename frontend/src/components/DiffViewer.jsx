import { useState, useEffect } from 'react';

/**
 * Component that generates and displays structured differences between two snapshots.
 * Shows changes in ports, services, vulnerabilities, and software versions.
 */
export default function DiffViewer({ selectedHost, selectedSnapshots }) {
  // Component state for diff data and loading states
  const [diff, setDiff] = useState(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  // Generate diff when two snapshots are selected
  useEffect(() => {
    if (!selectedHost || selectedSnapshots.length !== 2) {
      setDiff(null);
      return;
    }

    const fetchDiff = async () => {
      try {
        setLoading(true);
        const [snap1, snap2] = selectedSnapshots;
        const url = `/api/diff?host=${encodeURIComponent(selectedHost)}&idA=${snap1.id}&idB=${snap2.id}`;
        
        const response = await fetch(url);
        const data = await response.json();
        
        if (response.ok) {
          setDiff(data);
          setError('');
        } else {
          setError(data.error || 'Failed to generate diff');
        }
      } catch (err) {
        setError('Network error');
      } finally {
        setLoading(false);
      }
    };

    fetchDiff();
  }, [selectedHost, selectedSnapshots]);

  if (selectedSnapshots.length < 2) {
    return <div className="empty-state">Select two snapshots to compare</div>;
  }

  if (loading) return <div>Generating diff...</div>;
  if (error) return <div className="error">Error: {error}</div>;
  if (!diff) return null;

  // Render a section of the diff (ports, services, etc.)
  const renderDiffSection = (title, diffData, type) => {
    const hasChanges = diffData.added?.length > 0 || diffData.removed?.length > 0 || diffData.changed?.length > 0;
    
    if (!hasChanges) return null;

    return (
      <div className="diff-section">
        <h3>{title}</h3>
        {diffData.added?.length > 0 && (
          <div className="diff-added">
            <h4>Added:</h4>
            <ul>
              {diffData.added.map((item, idx) => (
                <li key={idx}>{type === 'ports' ? `Port ${item}` : item}</li>
              ))}
            </ul>
          </div>
        )}
        {diffData.removed?.length > 0 && (
          <div className="diff-removed">
            <h4>Removed:</h4>
            <ul>
              {diffData.removed.map((item, idx) => (
                <li key={idx}>{type === 'ports' ? `Port ${item}` : item}</li>
              ))}
            </ul>
          </div>
        )}
        {diffData.changed?.length > 0 && (
          <div className="diff-changed">
            <h4>Changed:</h4>
            <ul>
              {diffData.changed.map((item, idx) => (
                <li key={idx}>{item}</li>
              ))}
            </ul>
          </div>
        )}
      </div>
    );
  };

  // Check if there are any changes across all sections
  const hasAnyChanges = Object.values(diff.diff).some(section => 
    section.added?.length > 0 || section.removed?.length > 0 || section.changed?.length > 0
  );

  return (
    <div>
      <div style={{marginBottom: '16px'}}>
        <strong>Diff: Snapshot {diff.snapshotA} → {diff.snapshotB}</strong>
        <p>Host: {diff.host}</p>
      </div>
      
      {!hasAnyChanges ? (
        <div className="no-changes">No changes detected between snapshots</div>
      ) : (
        <div className="diff-results">
          {renderDiffSection('Ports', diff.diff.ports, 'ports')}
          {renderDiffSection('Services', diff.diff.services, 'services')}
          {renderDiffSection('Vulnerabilities', diff.diff.vulnerabilities, 'vulnerabilities')}
          {renderDiffSection('Software', diff.diff.software, 'software')}
        </div>
      )}
    </div>
  );
}