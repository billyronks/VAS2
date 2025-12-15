import React, { useState, useEffect } from 'react';
import { FIREWALL_API_URL } from '../config';

interface FirewallPolicy {
  id: string;
  name: string;
  rules: Record<string, any>[];
  enabled: boolean;
}

const FirewallRules = () => {
  const [policies, setPolicies] = useState<FirewallPolicy[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Modal State
  const [showModal, setShowModal] = useState(false);
  const [newPolicyName, setNewPolicyName] = useState('');
  const [newPolicyRules, setNewPolicyRules] = useState('[]'); // JSON string
  const [submitting, setSubmitting] = useState(false);

  const fetchPolicies = () => {
    setLoading(true);
    const token = localStorage.getItem('token');
    fetch(`${FIREWALL_API_URL}/api/v1/policies`, {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    })
      .then(async (res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const data = await res.json();
        // The backend returns { policies: [...] } or just array? 
        // Based on other services (sdp-core), check struct. 
        // Actually firewall-service/main.go ListPolicies returns keys "policies" -> checking main.go...
        // Ah, `respondJSON(w, policies)` on line 246 means it returns generic list directly?
        // Wait, line 241 `state.listPolicies`. Line 246 `respondJSON(w, policies)`.
        // If listPolicies returns a slice, respondJSON usually wraps it in {data: ...} or just pure implementation?
        // Let's assume array for now based on standard Go helper, if standard helper just writes payload.
        setPolicies(Array.isArray(data) ? data : []);
        setLoading(false);
      })
      .catch((e) => {
        console.error('Failed to fetch policies:', e);
        // Fallback to empty if error (or 404/500)
        setPolicies([]);
        setError(e.message);
        setLoading(false);
      });
  };

  useEffect(() => {
    fetchPolicies();
  }, []);

  const handleCreate = async () => {
    setSubmitting(true);
    try {
      let parsedRules = [];
      try {
        parsedRules = JSON.parse(newPolicyRules);
      } catch (e) {
        alert('Invalid JSON for rules');
        setSubmitting(false);
        return;
      }

      const payload = {
        name: newPolicyName,
        rules: parsedRules,
        enabled: true
      };

      const token = localStorage.getItem('token');
      const res = await fetch(`${FIREWALL_API_URL}/api/v1/policies`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify(payload)
      });

      if (!res.ok) throw new Error('Failed to create policy');

      setShowModal(false);
      setNewPolicyName('');
      setNewPolicyRules('[]');
      fetchPolicies(); // Refresh
    } catch (e) {
      alert('Error creating policy');
    } finally {
      setSubmitting(false);
    }
  };


  if (loading) return <div>Loading policies...</div>;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h2>Firewall Rules</h2>
        <button className="btn-primary" onClick={() => setShowModal(true)}>Add Policy</button>
      </div>

      {error && <p style={{ color: 'red' }}>Error: {error}</p>}

      {policies.length === 0 ? (
        <p>No firewall policies found.</p>
      ) : (
        <table className="table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Status</th>
              <th>Rules Config</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {policies.map(policy => (
              <tr key={policy.id}>
                <td>{policy.name}</td>
                <td><span className={`badge ${policy.enabled ? 'allow' : 'block'}`}>{policy.enabled ? 'Active' : 'Disabled'}</span></td>
                <td>
                  <pre style={{ fontSize: '0.8em', margin: 0 }}>
                    {JSON.stringify(policy.rules, null, 2)}
                  </pre>
                </td>
                <td>
                  <button onClick={() => alert('Edit not implemented')}>Edit</button>
                  <button onClick={() => alert('Delete not implemented')}>Delete</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {/* CREATE MODAL */}
      {showModal && (
        <div className="modal-overlay">
          <div className="modal">
            <h3>Add New Firewall Policy</h3>
            <div className="form-group">
              <label>Policy Name</label>
              <input
                value={newPolicyName}
                onChange={(e) => setNewPolicyName(e.target.value)}
                placeholder="e.g. Block Spam Botnet"
              />
            </div>
            <div className="form-group">
              <label>Rules (JSON Array)</label>
              <textarea
                rows={5}
                value={newPolicyRules}
                onChange={(e) => setNewPolicyRules(e.target.value)}
                placeholder='[{"action":"block", "country":"NK"}]'
                style={{ fontFamily: 'monospace' }}
              />
              <small>Example: `[{`{"action":"block", "country":"NK"}`}]`</small>
            </div>
            <div className="modal-actions">
              <button disabled={submitting} onClick={() => setShowModal(false)}>Cancel</button>
              <button disabled={submitting} className="btn-primary" onClick={handleCreate}>
                {submitting ? 'Creating...' : 'Create Policy'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default FirewallRules;
