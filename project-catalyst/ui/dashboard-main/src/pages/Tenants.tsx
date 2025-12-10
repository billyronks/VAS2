import React, { useEffect, useState } from 'react';
import { SDP_API_URL } from '../config';

interface Tenant {
  id: string;
  name: string;
  region: string;
  status: string;
  sandbox: boolean;
  createdAt: string;
}

const TenantsPage = () => {
  const [tenants, setTenants] = useState<Tenant[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Creation State
  const [showModal, setShowModal] = useState(false);
  const [newName, setNewName] = useState('');
  const [newRegion, setNewRegion] = useState('US-East');
  const [newSandbox, setNewSandbox] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const fetchTenants = () => {
    setLoading(true);
    const token = sessionStorage.getItem('sdp_token');
    fetch(`${SDP_API_URL}/api/v1/tenants`, {
      headers: { 'Authorization': `Bearer ${token}` }
    })
      .then(async (res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const data = await res.json();
        setTenants(data.tenants || []);
        setLoading(false);
      })
      .catch((e: any) => {
        console.error('Failed to fetch tenants:', e);
        setError(e.message);
        setLoading(false);
      });
  };

  useEffect(() => {
    // Authenticate first
    const init = async () => {
      try {
        // 1. Get Token
        const tokenRes = await fetch(`${SDP_API_URL}/api/v1/tokens`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ tenantId: 'admin-dashboard', scopes: ['admin'] })
        });
        if (!tokenRes.ok) throw new Error('Failed to obtain auth token');
        const tokenData = await tokenRes.json();
        const token = tokenData.token;

        // 2. Fetch Tenants using Token
        const res = await fetch(`${SDP_API_URL}/api/v1/tenants`, {
          headers: { 'Authorization': `Bearer ${token}` }
        });
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        const data = await res.json();
        setTenants(data.tenants || []);

        // Save token for create action
        sessionStorage.setItem('sdp_token', token);
        setLoading(false);
      } catch (e: any) {
        console.error('Auth/Fetch error:', e);
        setError(e.message);
        setLoading(false);
      }
    };
    init();
  }, []);

  const handleCreate = async () => {
    if (!newName) return alert('Name is required');
    setSubmitting(true);
    try {
      const payload = {
        name: newName,
        region: newRegion,
        sandboxEnabled: newSandbox
      };
      const token = sessionStorage.getItem('sdp_token');
      const res = await fetch(`${SDP_API_URL}/api/v1/tenants`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify(payload)
      });
      if (!res.ok) throw new Error('Failed to create tenant');

      setShowModal(false);
      setNewName('');
      setNewRegion('US-East');
      setNewSandbox(false);
      fetchTenants(); // Refresh list
    } catch (e: any) {
      alert('Error creating tenant');
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <div>Loading tenants...</div>;
  if (error) return <div style={{ color: 'red' }}>Error loading tenants: {error}</div>;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h2>Tenant Directory</h2>
        <button className="btn-primary" onClick={() => setShowModal(true)}>Provision Tenant</button>
      </div>
      <p>Manage provisioning states, sandbox environments, and SLA adherence.</p>

      {tenants.length === 0 ? (
        <p>No tenants found.</p>
      ) : (
        <table className="table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Region</th>
              <th>Status</th>
              <th>Sandbox</th>
            </tr>
          </thead>
          <tbody>
            {tenants.map((tenant) => (
              <tr key={tenant.id}>
                <td>{tenant.name}</td>
                <td>{tenant.region}</td>
                <td>{tenant.status}</td>
                <td>{tenant.sandbox ? 'Enabled' : 'Disabled'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {/* CREATE MODAL */}
      {showModal && (
        <div className="modal-overlay">
          <div className="modal">
            <h3>Provision New Tenant</h3>
            <div className="form-group">
              <label>Tenant Name</label>
              <input
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                placeholder="ACME Corp"
              />
            </div>
            <div className="form-group">
              <label>Region</label>
              <select value={newRegion} onChange={(e) => setNewRegion(e.target.value)}>
                <option value="US-East">US-East</option>
                <option value="EU-West">EU-West</option>
                <option value="AP-South">AP-South</option>
              </select>
            </div>
            <div className="form-group" style={{ flexDirection: 'row', alignItems: 'center', gap: '10px' }}>
              <input
                type="checkbox"
                checked={newSandbox}
                onChange={(e) => setNewSandbox(e.target.checked)}
                style={{ width: 'auto' }}
              />
              <label>Enable Sandbox Environment</label>
            </div>
            <div className="modal-actions">
              <button disabled={submitting} onClick={() => setShowModal(false)}>Cancel</button>
              <button disabled={submitting} className="btn-primary" onClick={handleCreate}>
                {submitting ? 'Provisioning...' : 'Provision'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default TenantsPage;
