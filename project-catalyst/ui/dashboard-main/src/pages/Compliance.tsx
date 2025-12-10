import React, { useEffect, useState } from 'react';
import { COMPLIANCE_API_URL } from '../config';
import './Tokens.css'; // Reusing styles

interface Policy {
    id: string;
    name: string;
    description: string;
    status: string;
    createdAt: string;
}

interface Audit {
    id: string;
    tenantId: string;
    actor: string;
    action: string;
    createdAt: string;
}

export default function CompliancePage() {
    const [activeTab, setActiveTab] = useState<'policies' | 'audits'>('policies');
    const [policies, setPolicies] = useState<Policy[]>([]);
    const [audits, setAudits] = useState<Audit[]>([]);
    const [loading, setLoading] = useState(false);

    // Policy Modal
    const [showModal, setShowModal] = useState(false);
    const [newPolicy, setNewPolicy] = useState({ name: '', description: '', status: 'active' });

    const fetchPolicies = async () => {
        setLoading(true);
        const token = sessionStorage.getItem('sdp_token');
        try {
            const res = await fetch(`${COMPLIANCE_API_URL}/api/v1/policies`, {
                headers: { 'Authorization': `Bearer ${token}` }
            });
            if (!res.ok) throw new Error('Failed to fetch policies');
            const data = await res.json();
            setPolicies(data || []);
        } catch (e) {
            console.error(e);
        } finally {
            setLoading(false);
        }
    };

    const fetchAudits = async () => {
        setLoading(true);
        const token = sessionStorage.getItem('sdp_token');
        try {
            const res = await fetch(`${COMPLIANCE_API_URL}/api/v1/audits`, {
                headers: { 'Authorization': `Bearer ${token}` }
            });
            if (!res.ok) throw new Error('Failed to fetch audits');
            const data = await res.json();
            setAudits(data.audits || []);
        } catch (e) {
            console.error(e);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        if (activeTab === 'policies') fetchPolicies();
        else fetchAudits();
    }, [activeTab]);

    const handleCreatePolicy = async () => {
        const token = sessionStorage.getItem('sdp_token');
        try {
            const res = await fetch(`${COMPLIANCE_API_URL}/api/v1/policies`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${token}`
                },
                body: JSON.stringify(newPolicy)
            });
            if (!res.ok) throw new Error('Failed to create policy');
            setShowModal(false);
            fetchPolicies();
            setNewPolicy({ name: '', description: '', status: 'active' });
        } catch (e) {
            alert('Error creating policy');
        }
    };

    const handleDeletePolicy = async (id: string) => {
        if (!confirm('Are you sure?')) return;
        const token = sessionStorage.getItem('sdp_token');
        try {
            const res = await fetch(`${COMPLIANCE_API_URL}/api/v1/policies/${id}`, {
                method: 'DELETE',
                headers: { 'Authorization': `Bearer ${token}` }
            });
            if (!res.ok) throw new Error('Failed to delete');
            fetchPolicies();
        } catch (e) {
            alert('Error deleting policy');
        }
    };

    return (
        <div>
            <h1>Compliance Management</h1>
            <div style={{ marginBottom: '20px', display: 'flex', gap: '10px' }}>
                <button
                    onClick={() => setActiveTab('policies')}
                    style={{ padding: '10px 20px', cursor: 'pointer', backgroundColor: activeTab === 'policies' ? '#2196f3' : '#ddd', color: activeTab === 'policies' ? 'white' : 'black', border: 'none', borderRadius: '4px' }}>
                    Policies
                </button>
                <button
                    onClick={() => setActiveTab('audits')}
                    style={{ padding: '10px 20px', cursor: 'pointer', backgroundColor: activeTab === 'audits' ? '#2196f3' : '#ddd', color: activeTab === 'audits' ? 'white' : 'black', border: 'none', borderRadius: '4px' }}>
                    Audit Logs
                </button>
            </div>

            {activeTab === 'policies' && (
                <div className="card">
                    <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '15px' }}>
                        <h2>Policies</h2>
                        <button onClick={() => setShowModal(true)} style={{ backgroundColor: '#4caf50', color: 'white', padding: '8px 16px', border: 'none', borderRadius: '4px', cursor: 'pointer' }}>
                            + Create Policy
                        </button>
                    </div>
                    {loading ? <p>Loading...</p> : (
                        <table className="table" style={{ width: '100%', textAlign: 'left' }}>
                            <thead>
                                <tr>
                                    <th>Name</th>
                                    <th>Description</th>
                                    <th>Status</th>
                                    <th>Actions</th>
                                </tr>
                            </thead>
                            <tbody>
                                {policies.map(p => (
                                    <tr key={p.id} style={{ borderBottom: '1px solid #eee' }}>
                                        <td style={{ padding: '10px' }}>{p.name}</td>
                                        <td>{p.description}</td>
                                        <td>{p.status}</td>
                                        <td>
                                            <button onClick={() => handleDeletePolicy(p.id)} style={{ color: 'red', border: 'none', background: 'none', cursor: 'pointer' }}>Delete</button>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>
            )}

            {activeTab === 'audits' && (
                <div className="card">
                    <h2>Audit Trail</h2>
                    {loading ? <p>Loading...</p> : (
                        <table className="table" style={{ width: '100%', textAlign: 'left' }}>
                            <thead>
                                <tr>
                                    <th>Time</th>
                                    <th>Tenant</th>
                                    <th>Actor</th>
                                    <th>Action</th>
                                </tr>
                            </thead>
                            <tbody>
                                {audits.map(a => (
                                    <tr key={a.id} style={{ borderBottom: '1px solid #eee' }}>
                                        <td style={{ padding: '10px' }}>{new Date(a.createdAt).toLocaleString()}</td>
                                        <td>{a.tenantId}</td>
                                        <td>{a.actor}</td>
                                        <td>{a.action}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    )}
                </div>
            )}

            {showModal && (
                <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                    <div style={{ backgroundColor: 'white', padding: '20px', borderRadius: '8px', width: '400px' }}>
                        <h3>New Policy</h3>
                        <div className="form-group">
                            <label>Name</label>
                            <input value={newPolicy.name} onChange={e => setNewPolicy({ ...newPolicy, name: e.target.value })} autoFocus />
                        </div>
                        <div className="form-group">
                            <label>Description</label>
                            <input value={newPolicy.description} onChange={e => setNewPolicy({ ...newPolicy, description: e.target.value })} />
                        </div>
                        <div className="form-group">
                            <label>Status</label>
                            <select value={newPolicy.status} onChange={e => setNewPolicy({ ...newPolicy, status: e.target.value })}>
                                <option value="active">Active</option>
                                <option value="inactive">Inactive</option>
                            </select>
                        </div>
                        <div style={{ marginTop: '20px', display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
                            <button onClick={() => setShowModal(false)}>Cancel</button>
                            <button onClick={handleCreatePolicy} style={{ backgroundColor: '#2196f3', color: 'white' }}>Save</button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
