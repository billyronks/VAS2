import React, { useEffect, useState } from 'react';
import { UMH_API_URL } from '../config';

interface RoutePolicy {
  id: string;
  name: string;
  priority: number;
  criteria: Record<string, any>;
  actions: Record<string, any>;
}

const RoutesPage: React.FC = () => {
  const [routes, setRoutes] = useState<RoutePolicy[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Creation State
  const [showModal, setShowModal] = useState(false);
  const [newName, setNewName] = useState('');
  const [newPriority, setNewPriority] = useState(1);
  const [newCriteria, setNewCriteria] = useState('{}');
  const [newActions, setNewActions] = useState('{}');
  const [submitting, setSubmitting] = useState(false);

  const fetchRoutes = () => {
    setLoading(true);
    const token = sessionStorage.getItem('sdp_token');
    fetch(`${UMH_API_URL}/api/v1/routes`, {
      headers: { 'Authorization': `Bearer ${token}` }
    })
      .then(async (res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data) => {
        setRoutes(Array.isArray(data) ? data : []);
        setLoading(false);
      })
      .catch((e: any) => {
        setError(e.message);
        setLoading(false);
      });
  };

  useEffect(() => {
    fetchRoutes();
  }, []);

  const handleCreate = async () => {
    if (!newName) return alert('Name is required');
    setSubmitting(true);
    try {
      let parsedCriteria = {};
      let parsedActions = {};
      try {
        parsedCriteria = JSON.parse(newCriteria);
        parsedActions = JSON.parse(newActions);
      } catch (e) {
        alert('Invalid JSON for Criteria or Actions');
        setSubmitting(false);
        return;
      }

      const payload = {
        name: newName,
        priority: Number(newPriority),
        criteria: parsedCriteria,
        actions: parsedActions
      };

      const token = sessionStorage.getItem('sdp_token');
      const res = await fetch(`${UMH_API_URL}/api/v1/routes`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${token}`
        },
        body: JSON.stringify(payload)
      });
      if (!res.ok) throw new Error('Failed to create route');

      setShowModal(false);
      setNewName('');
      setNewPriority(1);
      setNewCriteria('{}');
      setNewActions('{}');
      fetchRoutes();
    } catch (e: any) {
      alert('Error creating route');
      console.error(e);
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) return <div>Loading routes…</div>;
  if (error) return <div style={{ color: 'red' }}>Error loading routes: {error}</div>;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <h2>Routing Policies</h2>
        <button className="btn-primary" onClick={() => setShowModal(true)}>Add Route</button>
      </div>

      {routes.length === 0 ? (
        <p>No routes configured.</p>
      ) : (
        <table className="table">
          <thead>
            <tr>
              <th>Priority</th>
              <th>Name</th>
              <th>Criteria</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {routes.map((r) => (
              <tr key={r.id}>
                <td>{r.priority}</td>
                <td>{r.name}</td>
                <td><pre style={{ margin: 0, fontSize: '0.8em' }}>{JSON.stringify(r.criteria, null, 2)}</pre></td>
                <td><pre style={{ margin: 0, fontSize: '0.8em' }}>{JSON.stringify(r.actions, null, 2)}</pre></td>
              </tr>
            ))}
          </tbody>
        </table>
      )}

      {/* CREATE MODAL */}
      {showModal && (
        <div className="modal-overlay">
          <div className="modal">
            <h3>Configure New Route</h3>
            <div className="form-group">
              <label>Policy Name</label>
              <input
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                placeholder="e.g. VIP Voice Route"
              />
            </div>
            <div className="form-group">
              <label>Priority</label>
              <input
                type="number"
                value={newPriority}
                onChange={(e) => setNewPriority(Number(e.target.value))}
              />
            </div>
            <div className="form-group">
              <label>Criteria (JSON)</label>
              <textarea
                rows={3}
                style={{ fontFamily: 'monospace' }}
                value={newCriteria}
                onChange={(e) => setNewCriteria(e.target.value)}
                placeholder='{"channel": "voice"}'
              />
            </div>
            <div className="form-group">
              <label>Actions (JSON)</label>
              <textarea
                rows={3}
                style={{ fontFamily: 'monospace' }}
                value={newActions}
                onChange={(e) => setNewActions(e.target.value)}
                placeholder='{"gateway": "sip-trunk-1"}'
              />
            </div>
            <div className="modal-actions">
              <button disabled={submitting} onClick={() => setShowModal(false)}>Cancel</button>
              <button disabled={submitting} className="btn-primary" onClick={handleCreate}>
                {submitting ? 'Saving...' : 'Save Route'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export default RoutesPage;
