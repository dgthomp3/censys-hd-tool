import { useState, useEffect } from 'react';

/**
 * Component that displays a list of all hosts with their snapshot counts.
 * Refreshes automatically when new snapshots are uploaded.
 */
export default function HostList({ onHostSelect, refreshTrigger }) {
  // Component state for hosts data and loading states
  const [hosts, setHosts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  // Fetch hosts from the API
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

  // Fetch hosts on component mount and when refresh is triggered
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