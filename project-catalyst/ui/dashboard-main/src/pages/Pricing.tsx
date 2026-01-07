import React, { useState, useEffect } from 'react';

interface PricingEntry {
    telco: string;
    transactional: number;
    promotional: number;
}

const SAMPLE_DATA: PricingEntry[] = [
    { telco: 'MTN', transactional: 4.00, promotional: 2.00 },
    { telco: 'Airtel', transactional: 4.00, promotional: 2.00 },
    { telco: 'Glo', transactional: 4.00, promotional: 2.00 },
    { telco: '9Mobile', transactional: 4.00, promotional: 2.00 },
];

export default function Pricing() {
    const [pricing, setPricing] = useState<PricingEntry[]>([]);
    const [loading, setLoading] = useState(true);
    const [editing, setEditing] = useState<string | null>(null);
    const [editValues, setEditValues] = useState({ transactional: 0, promotional: 0 });
    const [isAddModalOpen, setIsAddModalOpen] = useState(false);
    const [newTelco, setNewTelco] = useState({ name: '', transactional: 4.00, promotional: 2.00 });

    const telcoColors: Record<string, string> = {
        'MTN': '#ffcc00',
        'Airtel': '#ff0000',
        'Glo': '#00cc44',
        '9Mobile': '#00cc00'
    };

    useEffect(() => {
        fetchPricing();
    }, []);

    const fetchPricing = async () => {
        try {
            const res = await fetch('/api/v1/pricing/sms', { credentials: 'include' });
            if (res.ok) {
                const data = await res.json();
                setPricing(data && data.length > 0 ? data : SAMPLE_DATA);
            } else {
                setPricing(SAMPLE_DATA);
            }
        } catch (err) {
            console.error(err);
            setPricing(SAMPLE_DATA);
        } finally {
            setLoading(false);
        }
    };

    const handleSave = async (telco: string) => {
        setEditing(null);
        fetchPricing();
    };

    const handleAddNew = async (e: React.FormEvent) => {
        e.preventDefault();
        setIsAddModalOpen(false);
        setNewTelco({ name: '', transactional: 4.00, promotional: 2.00 });
        fetchPricing();
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">SMS Pricing Configuration</h1>
                    <p className="page-subtitle">Manage SMS pricing per telco and message type</p>
                </div>
                <button className="btn btn-primary" onClick={() => setIsAddModalOpen(true)}>
                    <span>+</span> Add Telco Pricing
                </button>
            </header>

            <div className="card">
                {loading ? (
                    <div style={{ padding: '3rem', textAlign: 'center', color: 'var(--text-muted)' }}>Loading...</div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Telco</th>
                                <th>Transactional (NGN)</th>
                                <th>Promotional (NGN)</th>
                                <th style={{ width: '180px' }}>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {pricing.map(p => (
                                <tr key={p.telco}>
                                    <td>
                                        <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem' }}>
                                            <span style={{
                                                display: 'inline-block',
                                                width: '10px',
                                                height: '10px',
                                                borderRadius: '50%',
                                                boxShadow: `0 0 10px ${telcoColors[p.telco] || '#94a3b8'}`,
                                                background: telcoColors[p.telco] || '#94a3b8'
                                            }}></span>
                                            <span style={{ fontWeight: 600 }}>{p.telco}</span>
                                        </div>
                                    </td>
                                    <td>
                                        {editing === p.telco ? (
                                            <input
                                                type="number"
                                                step="0.01"
                                                className="form-input"
                                                value={editValues.transactional}
                                                onChange={e => setEditValues({ ...editValues, transactional: parseFloat(e.target.value) || 0 })}
                                                style={{ width: '100px', padding: '0.4rem' }}
                                            />
                                        ) : (
                                            <span className="badge badge-blue">
                                                ₦{p.transactional.toFixed(2)}
                                            </span>
                                        )}
                                    </td>
                                    <td>
                                        {editing === p.telco ? (
                                            <input
                                                type="number"
                                                step="0.01"
                                                className="form-input"
                                                value={editValues.promotional}
                                                onChange={e => setEditValues({ ...editValues, promotional: parseFloat(e.target.value) || 0 })}
                                                style={{ width: '100px', padding: '0.4rem' }}
                                            />
                                        ) : (
                                            <span className="badge badge-green">
                                                ₦{p.promotional.toFixed(2)}
                                            </span>
                                        )}
                                    </td>
                                    <td>
                                        {editing === p.telco ? (
                                            <div style={{ display: 'flex', gap: '0.5rem' }}>
                                                <button onClick={() => handleSave(p.telco)} className="btn btn-primary btn-sm">
                                                    Save
                                                </button>
                                                <button onClick={() => setEditing(null)} className="btn btn-secondary btn-sm">
                                                    Cancel
                                                </button>
                                            </div>
                                        ) : (
                                            <button
                                                onClick={() => {
                                                    setEditing(p.telco);
                                                    setEditValues({ transactional: p.transactional, promotional: p.promotional });
                                                }}
                                                className="btn btn-secondary btn-sm"
                                            >
                                                ✏️ Edit
                                            </button>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </div>

            {/* Add Modal */}
            {isAddModalOpen && (
                <div className="modal-overlay" onClick={() => setIsAddModalOpen(false)}>
                    <div className="modal-content" onClick={e => e.stopPropagation()}>
                        <div className="modal-header">
                            <h3>Add Telco Pricing</h3>
                            <button className="modal-close" onClick={() => setIsAddModalOpen(false)}>&times;</button>
                        </div>
                        <form onSubmit={handleAddNew}>
                            <div className="modal-body">
                                <div className="form-group">
                                    <label>Telco Name</label>
                                    <input
                                        type="text"
                                        className="form-input"
                                        placeholder="e.g. Starcomms"
                                        value={newTelco.name}
                                        onChange={e => setNewTelco({ ...newTelco, name: e.target.value })}
                                        required
                                    />
                                </div>
                                <div className="form-group">
                                    <label>Transactional Price (NGN)</label>
                                    <input
                                        type="number"
                                        step="0.01"
                                        className="form-input"
                                        value={newTelco.transactional}
                                        onChange={e => setNewTelco({ ...newTelco, transactional: parseFloat(e.target.value) || 0 })}
                                        required
                                    />
                                </div>
                                <div className="form-group">
                                    <label>Promotional Price (NGN)</label>
                                    <input
                                        type="number"
                                        step="0.01"
                                        className="form-input"
                                        value={newTelco.promotional}
                                        onChange={e => setNewTelco({ ...newTelco, promotional: parseFloat(e.target.value) || 0 })}
                                        required
                                    />
                                </div>
                            </div>
                            <div className="modal-footer">
                                <button type="button" className="btn btn-secondary" onClick={() => setIsAddModalOpen(false)}>Cancel</button>
                                <button type="submit" className="btn btn-primary">Add Pricing</button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}
