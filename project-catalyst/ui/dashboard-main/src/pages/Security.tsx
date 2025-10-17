const incidents = [
  { id: 'INC-1024', severity: 'Medium', status: 'Mitigated', description: 'Grey-route SMS anomaly detected' },
  { id: 'INC-1025', severity: 'Low', status: 'Open', description: 'New partner login from untrusted location' }
];

const SecurityPage = () => (
  <div>
    <h2>Security & Compliance</h2>
    <p>Real-time insight into firewall actions, consent audits, and compliance posture.</p>
    <table className="table">
      <thead>
        <tr>
          <th>Incident</th>
          <th>Severity</th>
          <th>Status</th>
          <th>Description</th>
        </tr>
      </thead>
      <tbody>
        {incidents.map(incident => (
          <tr key={incident.id}>
            <td>{incident.id}</td>
            <td>{incident.severity}</td>
            <td>{incident.status}</td>
            <td>{incident.description}</td>
          </tr>
        ))}
      </tbody>
    </table>
  </div>
);

export default SecurityPage;
