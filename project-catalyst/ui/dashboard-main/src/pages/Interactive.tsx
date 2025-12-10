import React, { useEffect, useState } from 'react';
import FlowDesigner from '../components/FlowDesigner';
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
    const [activeTab, setActiveTab] = useState<'flows' | 'sessions' | 'designer'>('flows');
    const [loading, setLoading] = useState(false);

    const fetchData = async () => {
        setLoading(true); // Don't block UI on refresh interval, maybe conditional? keeping simple.
        const token = sessionStorage.getItem('sdp_token');
        const headers = {
            'Authorization': `Bearer ${token}`,
            'Content-Type': 'application/json'
        };

        try {
            // Fetch Stats
            const statsRes = await fetch(`${API_URL}/api/v1/stats`);
            if (statsRes.ok) setStats(await statsRes.json());

            // Fetch Data based on Tab
            if (activeTab === 'flows') {
                const res = await fetch(`${API_URL}/api/v1/flows`, { headers });
                if (res.ok) {
                    const data = await res.json();
                    setFlows(data.flows || []);
                }
            } else if (activeTab === 'sessions') {
                const res = await fetch(`${API_URL}/api/v1/sessions`, { headers });
                if (res.ok) {
                    const data = await res.json();
                    setSessions(data.sessions || []);
                }
            }
        } catch (e) {
            console.error('Failed to fetch data', e);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        // Initial fetch
        fetchData();

        // Poll every 5 seconds if not in designer mode (to avoid re-renders or noise)
        // Although designer doesn't use these stats heavily, keeping stats updated is good.
        const interval = setInterval(fetchData, 5000);
        return () => clearInterval(interval);
    }, [activeTab]);

    return (
        <div>
            <h1>Interactive Gateway</h1>

            {/* Stats Cards */}
            <div className="cards">
                <div className="card">
                    <h3>Total Flows</h3>
                    <p>{stats?.flows_count ?? 0}</p>
                </div>
                <div className="card">
                    <h3>Active Sessions</h3>
                    <p>{stats?.active_sessions ?? 0}</p>
                </div>
            </div>

            {/* Main Content */}
            <div className="card">
                <div className="tabs">
                    <div
                        className={`tab ${activeTab === 'flows' ? 'active' : ''}`}
                        onClick={() => setActiveTab('flows')}
                    >
                        Flows
                    </div>
                    <div
                        className={`tab ${activeTab === 'sessions' ? 'active' : ''}`}
                        onClick={() => setActiveTab('sessions')}
                    >
                        Sessions
                    </div>
                    <div
                        className={`tab ${activeTab === 'designer' ? 'active' : ''}`}
                        onClick={() => setActiveTab('designer')}
                    >
                        Visual Designer
                    </div>
                </div>

                {activeTab === 'designer' ? (
                    <div style={{ padding: '1rem' }}>
                        <FlowDesigner />
                    </div>
                ) : (
                    <>
                        {loading && (flows.length === 0 && sessions.length === 0) ? <p style={{ color: 'var(--text-muted)' }}>Loading...</p> : (
                            <table className="table">
                                {/* Table Header */}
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
                                {/* Table Body */}
                                <tbody>
                                    {activeTab === 'flows' ? flows.map(f => (
                                        <tr key={f.id}>
                                            <td>{f.id.substring(0, 8)}...</td>
                                            <td>{f.name}</td>
                                            <td>{f.type}</td>
                                            <td>{f.version}</td>
                                            <td>{new Date(f.updatedAt).toLocaleString()}</td>
                                        </tr>
                                    )) : sessions.map(s => (
                                        <tr key={s.id}>
                                            <td>{s.id.substring(0, 8)}...</td>
                                            <td>{s.flowId}</td>
                                            <td>{s.channel}</td>
                                            <td>
                                                <span className={`status-pill ${s.status === 'active' ? 'status-success' : 'status-warning'}`}>
                                                    {s.status}
                                                </span>
                                            </td>
                                            <td>{new Date(s.startedAt).toLocaleString()}</td>
                                        </tr>
                                    ))}
                                    {activeTab === 'flows' && flows.length === 0 && <tr><td colSpan={5} style={{ textAlign: 'center', color: 'var(--text-muted)' }}>No flows found</td></tr>}
                                    {activeTab === 'sessions' && sessions.length === 0 && <tr><td colSpan={5} style={{ textAlign: 'center', color: 'var(--text-muted)' }}>No active sessions</td></tr>}
                                </tbody>
                            </table>
                        )}
                    </>
                )}
            </div>
        </div>
    );
}
