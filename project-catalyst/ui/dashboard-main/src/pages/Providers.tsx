import React, { useState, useEffect } from 'react';
import { MESSAGING_API_URL } from '../config';

interface ProviderConfig {
    id: string;
    name: string;
    type: 'smpp' | 'http';
    isDefault: boolean;
    config: Record<string, string>;
    createdAt: string;
    status?: string;
}

export default function ProvidersPage() {
    const [providers, setProviders] = useState<ProviderConfig[]>([]);
    const [loading, setLoading] = useState(true);
    const [isModalOpen, setIsModalOpen] = useState(false);

    // Form State
    const [formData, setFormData] = useState({
        id: '',
        name: '',
        type: 'smpp' as 'smpp' | 'http',
        isDefault: false,
        config: {} as Record<string, string>
    });

    // Helper to update nested config
    const setConfigField = (key: string, value: string) => {
        setFormData(prev => ({
            ...prev,
            config: { ...prev.config, [key]: value }
        }));
    };

    useEffect(() => {
        fetchProviders();
    }, []);

    const fetchProviders = async () => {
        try {
            const res = await fetch(`${MESSAGING_API_URL}/api/v1/providers`, {
                credentials: 'include' // Cookie Auth
            });
            if (res.ok) {
                const data = await res.json();
                setProviders(data || []);
            }
        } catch (err) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        try {
            // Auto-generate ID if empty (simple slug)
            const finalId = formData.id || formData.name.toLowerCase().replace(/\s+/g, '-');

            const payload = {
                ...formData,
                id: finalId,
                createdAt: new Date().toISOString()
            };

            const res = await fetch(`${MESSAGING_API_URL}/api/v1/providers`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                credentials: 'include', // Cookie Auth
                body: JSON.stringify(payload)
            });

            if (res.ok) {
                setIsModalOpen(false);
                fetchProviders();
                setFormData({ id: '', name: '', type: 'smpp', isDefault: false, config: {} });
            } else {
                alert('Failed to save provider');
            }
        } catch (err) {
            console.error(err);
        }
    };

    const handleRestart = async (providerId: string) => {
        if (!confirm('Restart this provider? This will briefly interrupt the connection.')) return;
        try {
            const res = await fetch(`${MESSAGING_API_URL}/api/v1/providers/restart?id=${providerId}`, {
                method: 'POST',
                credentials: 'include'
            });
            if (res.ok) {
                alert('Provider restarted successfully');
                fetchProviders();
            } else {
                alert('Failed to restart provider');
            }
        } catch (err) {
            console.error(err);
            alert('Error restarting provider');
        }
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">Provider Management</h1>
                    <p className="page-subtitle">Configure SMPP and HTTP connections for Messaging</p>
                </div>
                <button className="btn btn-primary" onClick={() => setIsModalOpen(true)}>
                    + Add Provider
                </button>
            </header>

            <div className="card">
                {loading ? (
                    <div style={{ padding: '2rem', textAlign: 'center', color: 'var(--text-muted)' }}>Loading providers...</div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Name</th>
                                <th>Protocol</th>
                                <th>Config Summary</th>
                                <th>Status</th>
                                <th>Role</th>
                                <th>Updated</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {providers.length === 0 ? (
                                <tr>
                                    <td colSpan={7} style={{ textAlign: 'center', padding: '2rem', color: 'var(--text-muted)' }}>
                                        No providers configured.
                                    </td>
                                </tr>
                            ) : (
                                providers.map(p => (
                                    <tr key={p.id}>
                                        <td style={{ fontWeight: 500 }}>
                                            {p.name}
                                            <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)', fontFamily: 'monospace' }}>{p.id}</div>
                                        </td>
                                        <td>
                                            <span className={`badge ${p.type === 'smpp' ? 'badge-blue' : 'badge-green'}`} style={{ textTransform: 'uppercase' }}>
                                                {p.type}
                                            </span>
                                        </td>
                                        <td style={{ fontSize: '0.85em', fontFamily: 'monospace', maxWidth: '300px', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                                            {p.type === 'smpp' ?
                                                `${p.config.user}@${p.config.addr}` :
                                                p.config.url}
                                        </td>
                                        <td>
                                            {p.status && (
                                                <span className={`badge ${p.status === 'connected' ? 'badge-green' :
                                                        p.status === 'inactive' ? 'badge-gray' :
                                                            p.status === 'active' ? 'badge-green' :
                                                                'badge-red'
                                                    }`} style={{ textTransform: 'uppercase' }}>
                                                    {p.status}
                                                </span>
                                            )}
                                        </td>
                                        <td>
                                            {p.isDefault && <span className="badge badge-yellow">DEFAULT</span>}
                                        </td>
                                        <td style={{ color: 'var(--text-muted)' }}>
                                            {new Date(p.createdAt).toLocaleDateString()}
                                        </td>
                                        <td>
                                            {p.type === 'smpp' && (
                                                <button
                                                    className="btn btn-secondary"
                                                    style={{ padding: '0.25rem 0.75rem', fontSize: '0.85rem' }}
                                                    onClick={() => handleRestart(p.id)}
                                                >
                                                    Restart
                                                </button>
                                            )}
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
                <div className="modal-overlay" onClick={() => setIsModalOpen(false)}>
                    <div className="modal-content" onClick={e => e.stopPropagation()}>
                        <div className="modal-header">
                            <h3>Configure New Provider</h3>
                            <button className="modal-close" onClick={() => setIsModalOpen(false)}>&times;</button>
                        </div>
                        <form onSubmit={handleCreate}>
                            <div className="modal-body">
                                <div className="form-group" style={{ display: 'grid', gridTemplateColumns: '2fr 1fr', gap: '1rem' }}>
                                    <div>
                                        <label>Friendly Name</label>
                                        <input
                                            type="text"
                                            className="form-input"
                                            placeholder="e.g. MTN Nigeria SMPP"
                                            value={formData.name}
                                            onChange={e => setFormData({ ...formData, name: e.target.value })}
                                            required
                                        />
                                    </div>
                                    <div>
                                        <label>Protocol</label>
                                        <select
                                            className="form-input"
                                            value={formData.type}
                                            onChange={e => setFormData({ ...formData, type: e.target.value as any })}
                                        >
                                            <option value="smpp">SMPP</option>
                                            <option value="http">HTTP / webhook</option>
                                        </select>
                                    </div>
                                </div>
                                <div className="form-group">
                                    <label>Provider ID (Slug)</label>
                                    <input
                                        type="text"
                                        className="form-input"
                                        placeholder="e.g. mtn-smpp"
                                        value={formData.id}
                                        onChange={e => setFormData({ ...formData, id: e.target.value })}
                                    />
                                    <small style={{ color: 'var(--text-muted)' }}>Leave empty to auto-generate from name</small>
                                </div>

                                <div style={{ borderTop: '1px solid var(--border-color)', margin: '1rem 0', paddingTop: '1rem' }}>
                                    <h4 style={{ marginBottom: '1rem', color: 'var(--primary-color)' }}>Connection Details</h4>

                                    {formData.type === 'smpp' ? (
                                        <>
                                            <div className="form-group">
                                                <label>Address (Host:Port)</label>
                                                <input
                                                    type="text"
                                                    className="form-input"
                                                    placeholder="127.0.0.1:2775"
                                                    value={formData.config.addr || ''}
                                                    onChange={e => setConfigField('addr', e.target.value)}
                                                    required
                                                />
                                            </div>
                                            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '1rem' }}>
                                                <div className="form-group">
                                                    <label>System ID (User)</label>
                                                    <input
                                                        type="text"
                                                        className="form-input"
                                                        value={formData.config.user || ''}
                                                        onChange={e => setConfigField('user', e.target.value)}
                                                        required
                                                    />
                                                </div>
                                                <div className="form-group">
                                                    <label>Password</label>
                                                    <input
                                                        type="password"
                                                        className="form-input"
                                                        value={formData.config.password || ''}
                                                        onChange={e => setConfigField('password', e.target.value)}
                                                        required
                                                    />
                                                </div>
                                            </div>
                                            <div className="form-group">
                                                <label>System Type</label>
                                                <input
                                                    type="text"
                                                    className="form-input"
                                                    value={formData.config.systemType || ''}
                                                    onChange={e => setConfigField('systemType', e.target.value)}
                                                />
                                            </div>
                                        </>
                                    ) : (
                                        <>
                                            <div className="form-group">
                                                <label>Endpoint URL</label>
                                                <input
                                                    type="url"
                                                    className="form-input"
                                                    placeholder="https://api.gateway.com/send"
                                                    value={formData.config.url || ''}
                                                    onChange={e => setConfigField('url', e.target.value)}
                                                    required
                                                />
                                            </div>
                                            <div className="form-group">
                                                <label>Auth Token / Key</label>
                                                <input
                                                    type="password"
                                                    className="form-input"
                                                    value={formData.config.token || ''}
                                                    onChange={e => setConfigField('token', e.target.value)}
                                                />
                                            </div>
                                        </>
                                    )}
                                </div>

                                <label style={{ display: 'flex', alignItems: 'center', cursor: 'pointer' }}>
                                    <input
                                        type="checkbox"
                                        style={{ marginRight: '0.5rem' }}
                                        checked={formData.isDefault}
                                        onChange={e => setFormData({ ...formData, isDefault: e.target.checked })}
                                    />
                                    Set as Default Route
                                </label>

                            </div>
                            <div className="modal-footer">
                                <button type="button" className="btn btn-secondary" onClick={() => setIsModalOpen(false)}>Cancel</button>
                                <button type="submit" className="btn btn-primary">Save Configuration</button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}
