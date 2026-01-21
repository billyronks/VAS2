import React, { useState, useEffect } from 'react';
import './pages.css';

interface RetryEntry {
    message_id: string;
    dest_addr: string;
    short_message: string;
    retry_number: number;
    next_send_time: number;
    is_last_retry: boolean;
    status: string;
    error_code: number;
}

interface RetryStats {
    pending: number;
    processing: number;
    failed_permanent: number;
    success_rate: number;
}

export default function RetryQueuePage() {
    const [entries, setEntries] = useState<RetryEntry[]>([]);
    const [loading, setLoading] = useState(true);
    const [stats, setStats] = useState<RetryStats>({
        pending: 0,
        processing: 0,
        failed_permanent: 0,
        success_rate: 0
    });

    useEffect(() => {
        fetchRetries();
        const interval = setInterval(fetchRetries, 3000);
        return () => clearInterval(interval);
    }, []);

    const fetchRetries = async () => {
        try {
            const res = await fetch('/api/v1/retries');
            if (res.ok) {
                const data = await res.json();
                setEntries(data.entries || []);
                setStats(data.stats || stats);
            }
        } catch (err) {
            console.error('Failed to fetch retries:', err);
        } finally {
            setLoading(false);
        }
    };

    const handleCancelRetry = async (messageId: string) => {
        if (!confirm('Cancel retry for this message?')) return;
        try {
            await fetch(`/api/v1/retries/${messageId}`, { method: 'DELETE' });
            fetchRetries();
        } catch (err) {
            console.error(err);
        }
    };

    const handleForceRetry = async (messageId: string) => {
        try {
            await fetch(`/api/v1/retries/${messageId}/force`, { method: 'POST' });
            fetchRetries();
        } catch (err) {
            console.error(err);
        }
    };

    const formatTimeUntil = (unixSeconds: number) => {
        const now = Math.floor(Date.now() / 1000);
        const diff = unixSeconds - now;
        if (diff <= 0) return 'Now';
        if (diff < 60) return `${diff}s`;
        if (diff < 3600) return `${Math.floor(diff / 60)}m`;
        return `${Math.floor(diff / 3600)}h ${Math.floor((diff % 3600) / 60)}m`;
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">🔄 Retry Queue</h1>
                    <p className="page-subtitle">Failed Message Retries - Exponential Backoff Management</p>
                </div>
                <div className="header-actions">
                    <button className="btn btn-secondary" onClick={fetchRetries}>
                        🔄 Refresh
                    </button>
                    <button className="btn btn-danger" onClick={() => alert('Clear all pending retries?')}>
                        🗑️ Clear Queue
                    </button>
                </div>
            </header>

            {/* Stats Cards */}
            <div className="stats-row">
                <div className="stat-card stat-warning">
                    <div className="stat-label">Pending Retries</div>
                    <div className="stat-value">{stats.pending.toLocaleString()}</div>
                </div>
                <div className="stat-card stat-info">
                    <div className="stat-label">Processing Now</div>
                    <div className="stat-value">{stats.processing.toLocaleString()}</div>
                </div>
                <div className="stat-card stat-danger">
                    <div className="stat-label">Permanently Failed</div>
                    <div className="stat-value">{stats.failed_permanent.toLocaleString()}</div>
                </div>
                <div className="stat-card stat-success">
                    <div className="stat-label">Success Rate</div>
                    <div className="stat-value">{stats.success_rate}%</div>
                </div>
            </div>

            {/* Retry Settings Card */}
            <div className="card settings-card">
                <h3>Retry Configuration</h3>
                <div className="settings-grid">
                    <div className="setting-item">
                        <span className="setting-label">First Retry Delay</span>
                        <span className="setting-value">5 seconds</span>
                    </div>
                    <div className="setting-item">
                        <span className="setting-label">Max Delay</span>
                        <span className="setting-value">1 hour</span>
                    </div>
                    <div className="setting-item">
                        <span className="setting-label">Multiplier</span>
                        <span className="setting-value">2.0x</span>
                    </div>
                    <div className="setting-item">
                        <span className="setting-label">Validity Period</span>
                        <span className="setting-value">4 hours</span>
                    </div>
                </div>
            </div>

            {/* Retry Queue Table */}
            <div className="card">
                <h2>Pending Retries</h2>
                {loading ? (
                    <div className="loading-state">Loading retry queue...</div>
                ) : entries.length === 0 ? (
                    <div className="empty-state success-state">
                        <span className="success-icon">✅</span>
                        <p>No pending retries</p>
                        <small>All messages were delivered successfully or expired</small>
                    </div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Message ID</th>
                                <th>Destination</th>
                                <th>Message</th>
                                <th>Retry #</th>
                                <th>Next Retry</th>
                                <th>Last Error</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {entries.map((entry, i) => (
                                <tr key={i} className={entry.is_last_retry ? 'row-warning' : ''}>
                                    <td style={{ fontFamily: 'monospace', fontSize: '0.8em' }}>
                                        {entry.message_id.substring(0, 12)}...
                                    </td>
                                    <td>{entry.dest_addr}</td>
                                    <td style={{ maxWidth: '200px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                        {entry.short_message}
                                    </td>
                                    <td>
                                        <span className={`badge ${entry.retry_number > 3 ? 'badge-red' : 'badge-yellow'}`}>
                                            #{entry.retry_number}
                                        </span>
                                        {entry.is_last_retry && (
                                            <span className="badge badge-red" style={{ marginLeft: '4px' }}>FINAL</span>
                                        )}
                                    </td>
                                    <td style={{ fontFamily: 'monospace', color: 'var(--blue)' }}>
                                        {formatTimeUntil(entry.next_send_time)}
                                    </td>
                                    <td style={{ color: 'var(--red)', fontFamily: 'monospace' }}>
                                        {entry.error_code || '-'}
                                    </td>
                                    <td>
                                        <button className="btn btn-xs btn-primary" onClick={() => handleForceRetry(entry.message_id)} title="Force retry now">
                                            ⚡
                                        </button>
                                        <button className="btn btn-xs btn-danger" onClick={() => handleCancelRetry(entry.message_id)} title="Cancel retry" style={{ marginLeft: '4px' }}>
                                            ✕
                                        </button>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </div>
        </div>
    );
}
