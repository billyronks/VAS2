import React, { useEffect, useState } from 'react';
import { FIREWALL_API_URL } from '../config';

interface Incident {
  id: string;
  severity: string;
  status: string;
  description: string;
  detectedAt: string;
}

const SecurityPage = () => {
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetch(`${FIREWALL_API_URL}/api/v1/incidents`)
      .then(async (res) => {
        if (!res.ok) throw new Error('Failed to fetch incidents');
        const data = await res.json();
        // Backend respondJSON is likely direct array or { incidents: [] }
        // Looking at main.go: respondJSON(w, incidents) -> where incidents is []incident.
        // So likely direct array.
        setIncidents(Array.isArray(data) ? data : []);
        setLoading(false);
      })
      .catch((e) => {
        console.error('Fetch error:', e);
        setLoading(false);
      });
  }, []);

  if (loading) return <div>Loading security incidents...</div>;

  return (
    <div>
      <h2>Security & Compliance</h2>
      <p>Real-time insight into firewall actions, consent audits, and compliance posture.</p>

      {incidents.length === 0 ? (
        <p>No active security incidents detected.</p>
      ) : (
        <table className="table">
          <thead>
            <tr>
              <th>Detected</th>
              <th>Incident ID</th>
              <th>Severity</th>
              <th>Status</th>
              <th>Description</th>
            </tr>
          </thead>
          <tbody>
            {incidents.map(incident => (
              <tr key={incident.id}>
                <td>{new Date(incident.detectedAt).toLocaleString()}</td>
                <td>{incident.id}</td>
                <td><span className={`badge ${incident.severity.toLowerCase()}`}>{incident.severity}</span></td>
                <td>{incident.status}</td>
                <td>{incident.description}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
};

export default SecurityPage;
