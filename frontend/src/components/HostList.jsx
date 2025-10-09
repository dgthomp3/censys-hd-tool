import { useState, useEffect } from 'react';

export default function HostList({ onHostSelect, refreshTrigger }) {
  const [hosts, setHosts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const fetchHosts = async () => {
    try {
      setLoading(true);
      const response = await fetch('/api/hosts');
      const data = await response.json();
      
      if (response.ok) {
        setHosts(data);
        setError('');
      } else {
        setError(data.error || 'Failed to fetch hosts');
      }
    } catch (err) {
      setError('Network error');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchHosts();
  }, [refreshTrigger]);

  if (loading) return <div>Loading hosts...</div>;
  if (error) return <div className="error">Error: {error}</div>;

  return (
    <div>
      {hosts.length === 0 ? (
        <div className="empty-state">No hosts found. Upload some snapshots to get started.</div>
      ) : (
        <div className="host-grid">
          {hosts.map((host) => (
            <div 
              key={host.host} 
              className="host-card"
              onClick={() => onHostSelect(host.host)}
            >
              <h3>{host.host}</h3>
              <p>{host.count} snapshots</p>
              <p>Last seen: {new Date(host.lastSeen).toLocaleString()}</p>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}