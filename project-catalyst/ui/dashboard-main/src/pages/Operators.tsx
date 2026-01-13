import React, { useState, useEffect } from 'react';

interface Operator {
    id: string;
    name: string;
    mcc: string;
    mnc: string;
    country: string;
    status: 'active' | 'inactive';
}

export default function OperatorsPage() {
    const [operators, setOperators] = useState<Operator[]>([]);
    const [isLoading, setIsLoading] = useState(true);
    const [isModalOpen, setIsModalOpen] = useState(false);
    const [formData, setFormData] = useState<Partial<Operator>>({ status: 'active', country: 'Nigeria' });
    const [editingId, setEditingId] = useState<string | null>(null);

    // Fetch Operators from Backend
    const fetchOperators = async () => {
        setIsLoading(true);
        try {
            const res = await fetch('/api/v1/operators');
            const data = await res.json();
            // Backend returns array directly or inside object depending on respondJSON helper
            // Based on server.go code: respondJSON(w, s.state.listOperators()) -> returns array directly
            if (Array.isArray(data)) {
                setOperators(data);
            } else {
                setOperators([]);
            }
        } catch (err) {
            console.error('Failed to fetch operators:', err);
        } finally {
            setIsLoading(false);
        }
    };

    useEffect(() => {
        fetchOperators();
    }, []);

    const handleSave = async (e: React.FormEvent) => {
        e.preventDefault();

        try {
            const method = 'POST'; // We use POST for both create and update (Upsert logic in backend)
            // If API distinguished PUT, we would switch. Logic in sdp-core handles ID check.
            const payload = {
                ...formData,
                id: editingId || undefined // if ID is missing backend generates it
            };

            const res = await fetch('/api/v1/operators', {
                method: method,
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });

            if (res.ok) {
                await fetchOperators(); // Reload list
                closeModal();
            } else {
                alert('Failed to save operator');
            }
        } catch (err) {
            console.error('Error saving:', err);
        }
    };

    const handleEdit = (op: Operator) => {
        setFormData(op);
        setEditingId(op.id);
        setIsModalOpen(true);
    };

    const closeModal = () => {
        setIsModalOpen(false);
        setFormData({ status: 'active', country: 'Nigeria' });
        setEditingId(null);
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">Network Operators</h1>
                    <p className="page-subtitle">Manage Mobile Network Operators (MNOs) and configurations</p>
                </div>
                <button className="btn btn-primary" onClick={() => setIsModalOpen(true)}>
                    + Add Operator
                </button>
            </header>

            <div className="card">
                {isLoading ? (
                    <div style={{ padding: '2rem', textAlign: 'center', color: '#666' }}>Loading operators...</div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Name</th>
                                <th>MCC</th>
                                <th>MNC</th>
                                <th>Country</th>
                                <th>Status</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {operators.length === 0 ? (
                                <tr>
                                    <td colSpan={6} style={{ textAlign: 'center', padding: '2rem' }}>No operators found. Add one to get started.</td>
                                </tr>
                            ) : (
                                operators.map(op => (
                                    <tr key={op.id}>
                                        <td style={{ fontWeight: 500 }}>{op.name}</td>
                                        <td style={{ fontFamily: 'monospace' }}>{op.mcc}</td>
                                        <td style={{ fontFamily: 'monospace' }}>{op.mnc}</td>
                                        <td>{op.country}</td>
                                        <td>
                                            <span className={`badge ${op.status === 'active' ? 'badge-green' : 'badge-gray'}`}>
                                                {op.status}
                                            </span>
                                        </td>
                                        <td>
                                            <button
                                                className="btn btn-secondary"
                                                style={{ padding: '0.25rem 0.75rem', fontSize: '0.85rem' }}
                                                onClick={() => handleEdit(op)}
                                            >
                                                Edit
                                            </button>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                )}
            </div>

            {/* Modal */}
            {isModalOpen && (
                <div className="modal-overlay" onClick={closeModal}>
                    <div className="modal-content" onClick={e => e.stopPropagation()}>
                        <div className="modal-header">
                            <h3>{editingId ? 'Edit Operator' : 'Add New Operator'}</h3>
                            <button className="modal-close" onClick={closeModal}>&times;</button>
                        </div>
                        <form onSubmit={handleSave}>
                            <div className="modal-body">
                                <div className="form-group">
                                    <label>Operator Name</label>
                                    <input
                                        className="form-input"
                                        value={formData.name || ''}
                                        onChange={e => setFormData({ ...formData, name: e.target.value })}
                                        required
                                        placeholder="e.g. MTN"
                                    />
                                </div>
                                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1rem' }}>
                                    <div className="form-group">
                                        <label>MCC</label>
                                        <input
                                            className="form-input"
                                            value={formData.mcc || ''}
                                            onChange={e => setFormData({ ...formData, mcc: e.target.value })}
                                            required
                                            placeholder="621"
                                        />
                                    </div>
                                    <div className="form-group">
                                        <label>MNC</label>
                                        <input
                                            className="form-input"
                                            value={formData.mnc || ''}
                                            onChange={e => setFormData({ ...formData, mnc: e.target.value })}
                                            required
                                            placeholder="30"
                                        />
                                    </div>
                                </div>
                                <div className="form-group">
                                    <label>Country</label>
                                    <input
                                        className="form-input"
                                        value={formData.country || ''}
                                        onChange={e => setFormData({ ...formData, country: e.target.value })}
                                    />
                                </div>
                                <div className="form-group">
                                    <label>Status</label>
                                    <select
                                        className="form-input"
                                        value={formData.status}
                                        onChange={e => setFormData({ ...formData, status: e.target.value as any })}
                                    >
                                        <option value="active">Active</option>
                                        <option value="inactive">Inactive</option>
                                    </select>
                                </div>
                            </div>
                            <div className="modal-footer">
                                <button type="button" className="btn btn-secondary" onClick={closeModal}>Cancel</button>
                                <button type="submit" className="btn btn-primary">Save Operator</button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}
