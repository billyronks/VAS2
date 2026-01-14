import React, { useState, useEffect } from 'react';
import { SDP_API_URL } from '../config';

interface ConnectionStatus {
    id: string;
    name: string;
    type: string;   // HTTP / SMPP
    status: string; // UP / DOWN / CONNECTING
    details: string;
    lastSeen: string;
}

export default function BindManagementPage() {
    const [connections, setConnections] = useState<ConnectionStatus[]>([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        fetchConnections();
    }, []);

    const fetchConnections = async () => {
        try {
            const res = await fetch(`${SDP_API_URL}/api/v1/connections`, {
                credentials: 'include'
            });
            if (res.ok) {
                const data = await res.json();
                setConnections(data || []);
            }
        } catch (err) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">Binds</h1>
                    <p className="page-subtitle">USSD & SMS Connection Status (Operators & Gateways)</p>
                </div>
                <button className="btn btn-primary" onClick={() => alert("To add binds, please configure Operators")}>
                    Configure Operators
                </button>
            </header>

            <div className="card">
                {loading ? (
                    <div style={{ padding: '2rem', textAlign: 'center', color: 'var(--text-muted)' }}>Loading connections...</div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Name</th>
                                <th>Type</th>
                                <th>Status</th>
                                <th>Details</th>
                                <th>Last Seen</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {connections.length === 0 ? (
                                <tr>
                                    <td colSpan={6} style={{ textAlign: 'center', padding: '2rem', color: 'var(--text-muted)' }}>
                                        No active binds found. Configure Operators to see connections here.
                                    </td>
                                </tr>
                            ) : (
                                connections.map(c => (
                                    <tr key={c.id}>
                                        <td style={{ fontWeight: 500 }}>{c.name}</td>
                                        <td>
                                            <span className={`badge ${c.type === 'SMPP' ? 'badge-blue' : 'badge-green'}`}>
                                                {c.type}
                                            </span>
                                        </td>
                                        <td>
                                            <span className={`badge ${c.status === 'UP' ? 'badge-green' :
                                                    c.status === 'DOWN' ? 'badge-red' :
                                                        'badge-yellow'
                                                }`}>
                                                {c.status}
                                            </span>
                                        </td>
                                        <td style={{ color: 'var(--text-muted)' }}>{c.details}</td>
                                        <td style={{ fontFamily: 'monospace', fontSize: '0.85em' }}>
                                            {new Date(c.lastSeen).toLocaleString()}
                                        </td>
                                        <td>
                                            <button className="btn btn-secondary" style={{ fontSize: '0.8rem', padding: '0.2rem 0.5rem' }}>
                                                Check Health
                                            </button>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                )}
            </div>
        </div>
    );
}

