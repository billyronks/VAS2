import React, { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';

import { INTERACTIVE_API_URL } from '../config';

const API_URL = INTERACTIVE_API_URL || 'http://localhost:8094';

interface Flow {
    id: string;
    name: string;
    type: string;
    version: string;
    updatedAt: string;
}

interface Session {
    id: string;
    flowId: string;
    tenantId: string;
    channel: string;
    status: string;
    startedAt: string;
}

interface Stats {
    flows_count: number;
    active_sessions: number;
}

export default function InteractivePage() {
    const [stats, setStats] = useState<Stats | null>(null);
    const [flows, setFlows] = useState<Flow[]>([]);
    const [sessions, setSessions] = useState<Session[]>([]);
    const [activeTab, setActiveTab] = useState<'flows' | 'sessions'>('flows');
    const [loading, setLoading] = useState(false);

    const fetchData = async () => {
        setLoading(true);
        const token = sessionStorage.getItem('sdp_token');
        const headers = { 'Authorization': `Bearer ${token}` };

        try {
            // Fetch Stats
            const statsRes = await fetch(`${API_URL}/api/v1/stats`);
            if (statsRes.ok) setStats(await statsRes.json());

            // Fetch Data based on Tab
            if (activeTab === 'flows') {
                const res = await fetch(`${API_URL}/api/v1/flows`, { headers });
                const data = await res.json();
                setFlows(data.flows || []);
            } else {
                const res = await fetch(`${API_URL}/api/v1/sessions`, { headers });
                const data = await res.json();
                setSessions(data.sessions || []); // Protocol buffer might return {sessions: []}
            }
        } catch (e) {
            console.error('Failed to fetch data', e);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchData();
        const interval = setInterval(fetchData, 5000);
        return () => clearInterval(interval);
    }, [activeTab]);

    return (
        <div>
            <h1>Interactive Gateway</h1>

            {/* Stats Cards */}
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '20px', marginBottom: '20px' }}>
                <div className="card">
                    <h3>Total Flows</h3>
                    <p style={{ fontSize: '24px', fontWeight: 'bold' }}>{stats?.flows_count ?? 0}</p>
                </div>
                <div className="card">
                    <h3>Active Sessions</h3>
                    <p style={{ fontSize: '24px', fontWeight: 'bold' }}>{stats?.active_sessions ?? 0}</p>
                </div>
            </div>

            {/* Main Content */}
            <div className="card">
                <div style={{ borderBottom: '1px solid #ddd', marginBottom: '15px', display: 'flex', gap: '20px' }}>
                    <h3
                        style={{ cursor: 'pointer', borderBottom: activeTab === 'flows' ? '2px solid #2196f3' : 'none', paddingBottom: '10px' }}
                        onClick={() => setActiveTab('flows')}
                    >
                        Flows
                    </h3>
                    <h3
                        style={{ cursor: 'pointer', borderBottom: activeTab === 'sessions' ? '2px solid #2196f3' : 'none', paddingBottom: '10px' }}
                        onClick={() => setActiveTab('sessions')}
                    >
                        Sessions
                    </h3>
                </div>

                {loading && (flows.length === 0 && sessions.length === 0) ? <p>Loading...</p> : (
                    <table className="table" style={{ width: '100%', textAlign: 'left' }}>
                        <thead>
                            {activeTab === 'flows' ? (
                                <tr>
                                    <th>ID</th>
                                    <th>Name</th>
                                    <th>Type</th>
                                    <th>Version</th>
                                    <th>Updated</th>
                                </tr>
                            ) : (
                                <tr>
                                    <th>ID</th>
                                    <th>Flow ID</th>
                                    <th>Channel</th>
                                    <th>Status</th>
                                    <th>Started</th>
                                </tr>
                            )}
                        </thead>
                        <tbody>
                            {activeTab === 'flows' ? flows.map(f => (
                                <tr key={f.id} style={{ borderBottom: '1px solid #eee' }}>
                                    <td>{f.id.substring(0, 8)}...</td>
                                    <td>{f.name}</td>
                                    <td>{f.type}</td>
                                    <td>{f.version}</td>
                                    <td>{new Date(f.updatedAt).toLocaleString()}</td>
                                </tr>
                            )) : sessions.map(s => (
                                <tr key={s.id} style={{ borderBottom: '1px solid #eee' }}>
                                    <td>{s.id.substring(0, 8)}...</td>
                                    <td>{s.flowId}</td>
                                    <td>{s.channel}</td>
                                    <td>
                                        <span style={{ padding: '4px 8px', borderRadius: '4px', backgroundColor: '#e3f2fd', color: '#1565c0' }}>
                                            {s.status}
                                        </span>
                                    </td>
                                    <td>{new Date(s.startedAt).toLocaleString()}</td>
                                </tr>
                            ))}
                            {activeTab === 'flows' && flows.length === 0 && <tr><td colSpan={5}>No flows found</td></tr>}
                            {activeTab === 'sessions' && sessions.length === 0 && <tr><td colSpan={5}>No active sessions</td></tr>}
                        </tbody>
                    </table>
                )}
            </div>
        </div>
    );
}
