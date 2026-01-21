import React, { useState, useEffect } from 'react';
import './pages.css';

interface BroadcastTask {
    id: string;
    name: string;
    status: 'CREATING' | 'CREATED' | 'PENDING' | 'PROCESSING' | 'COMPLETE' | 'FAILED';
    total_recipients: number;
    sent_count: number;
    delivered_count: number;
    failed_count: number;
    created_at: string;
    completed_at?: string;
}

export default function BroadcastPage() {
    const [tasks, setTasks] = useState<BroadcastTask[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [uploading, setUploading] = useState(false);

    // Form state
    const [formData, setFormData] = useState({
        name: '',
        sender_id: '',
        file: null as File | null,
        request_dlr: true
    });

    useEffect(() => {
        fetchTasks();
        const interval = setInterval(fetchTasks, 5000);
        return () => clearInterval(interval);
    }, []);

    const fetchTasks = async () => {
        try {
            const res = await fetch('/api/v1/broadcasts');
            if (res.ok) {
                const data = await res.json();
                setTasks(data || []);
            }
        } catch (err) {
            console.error('Failed to fetch broadcasts:', err);
        } finally {
            setLoading(false);
        }
    };

    const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
        if (e.target.files && e.target.files[0]) {
            setFormData({ ...formData, file: e.target.files[0] });
        }
    };

    const handleUpload = async () => {
        if (!formData.file || !formData.name) {
            alert('Please provide a name and select a CSV file');
            return;
        }

        setUploading(true);
        const data = new FormData();
        data.append('name', formData.name);
        data.append('sender_id', formData.sender_id);
        data.append('file', formData.file);
        data.append('request_dlr', String(formData.request_dlr));

        try {
            const res = await fetch('/api/v1/broadcasts', {
                method: 'POST',
                body: data
            });

            if (res.ok) {
                setShowModal(false);
                setFormData({ name: '', sender_id: '', file: null, request_dlr: true });
                fetchTasks();
            } else {
                alert('Failed to create broadcast');
            }
        } catch (err) {
            alert('Error uploading broadcast');
        } finally {
            setUploading(false);
        }
    };

    const handleStart = async (id: string) => {
        try {
            await fetch(`/api/v1/broadcasts/${id}/start`, { method: 'POST' });
            fetchTasks();
        } catch (err) {
            console.error(err);
        }
    };

    const getStatusColor = (status: string) => {
        const colors: Record<string, string> = {
            'COMPLETE': 'var(--green)',
            'PROCESSING': 'var(--blue)',
            'PENDING': 'var(--yellow)',
            'CREATED': 'var(--cyan)',
            'CREATING': 'var(--purple)',
            'FAILED': 'var(--red)'
        };
        return colors[status] || 'var(--text-muted)';
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">📢 Broadcast SMS</h1>
                    <p className="page-subtitle">Bulk SMS Campaigns - Upload CSV, Schedule & Monitor</p>
                </div>
                <button className="btn btn-primary" onClick={() => setShowModal(true)}>
                    + New Campaign
                </button>
            </header>

            {/* Stats Cards */}
            <div className="stats-row">
                <div className="stat-card">
                    <div className="stat-label">Active Campaigns</div>
                    <div className="stat-value">{tasks.filter(t => t.status === 'PROCESSING').length}</div>
                </div>
                <div className="stat-card">
                    <div className="stat-label">Completed Today</div>
                    <div className="stat-value">
                        {tasks.filter(t => t.status === 'COMPLETE' && new Date(t.completed_at || '').toDateString() === new Date().toDateString()).length}
                    </div>
                </div>
                <div className="stat-card">
                    <div className="stat-label">Total Messages Sent</div>
                    <div className="stat-value">{tasks.reduce((sum, t) => sum + t.sent_count, 0).toLocaleString()}</div>
                </div>
                <div className="stat-card">
                    <div className="stat-label">Delivery Rate</div>
                    <div className="stat-value">
                        {tasks.reduce((sum, t) => sum + t.sent_count, 0) > 0
                            ? Math.round((tasks.reduce((sum, t) => sum + t.delivered_count, 0) / tasks.reduce((sum, t) => sum + t.sent_count, 0)) * 100)
                            : 0}%
                    </div>
                </div>
            </div>

            {/* Campaigns Table */}
            <div className="card">
                <h2>Campaign History</h2>
                {loading ? (
                    <div className="loading-state">Loading campaigns...</div>
                ) : tasks.length === 0 ? (
                    <div className="empty-state">
                        <p>No broadcast campaigns yet</p>
                        <button className="btn btn-primary" onClick={() => setShowModal(true)}>
                            Create Your First Campaign
                        </button>
                    </div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Campaign</th>
                                <th>Status</th>
                                <th>Recipients</th>
                                <th>Sent</th>
                                <th>Delivered</th>
                                <th>Failed</th>
                                <th>Created</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {tasks.map(task => (
                                <tr key={task.id}>
                                    <td style={{ fontWeight: 500 }}>{task.name}</td>
                                    <td>
                                        <span className="badge" style={{ backgroundColor: getStatusColor(task.status), color: '#fff' }}>
                                            {task.status}
                                        </span>
                                    </td>
                                    <td>{task.total_recipients.toLocaleString()}</td>
                                    <td style={{ color: 'var(--blue)' }}>{task.sent_count.toLocaleString()}</td>
                                    <td style={{ color: 'var(--green)' }}>{task.delivered_count.toLocaleString()}</td>
                                    <td style={{ color: 'var(--red)' }}>{task.failed_count.toLocaleString()}</td>
                                    <td style={{ fontFamily: 'monospace', fontSize: '0.85em' }}>
                                        {new Date(task.created_at).toLocaleString()}
                                    </td>
                                    <td>
                                        {task.status === 'CREATED' && (
                                            <button className="btn btn-success btn-sm" onClick={() => handleStart(task.id)}>
                                                ▶ Start
                                            </button>
                                        )}
                                        {task.status === 'COMPLETE' && (
                                            <a href={`/api/v1/broadcasts/${task.id}/report`} className="btn btn-secondary btn-sm">
                                                📥 Report
                                            </a>
                                        )}
                                        {task.status === 'PROCESSING' && (
                                            <span style={{ color: 'var(--blue)', fontSize: '0.9em' }}>
                                                ⏳ {Math.round((task.sent_count / task.total_recipients) * 100)}%
                                            </span>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </div>

            {/* Upload Modal */}
            {showModal && (
                <div className="modal-overlay" onClick={() => setShowModal(false)}>
                    <div className="modal" onClick={e => e.stopPropagation()}>
                        <h2>Create Broadcast Campaign</h2>
                        
                        <div className="form-group">
                            <label>Campaign Name *</label>
                            <input
                                type="text"
                                value={formData.name}
                                onChange={e => setFormData({ ...formData, name: e.target.value })}
                                placeholder="e.g. January Promo"
                            />
                        </div>

                        <div className="form-group">
                            <label>Sender ID</label>
                            <input
                                type="text"
                                value={formData.sender_id}
                                onChange={e => setFormData({ ...formData, sender_id: e.target.value })}
                                placeholder="e.g. MyBrand"
                            />
                        </div>

                        <div className="form-group">
                            <label>CSV File *</label>
                            <div className="file-upload">
                                <input type="file" accept=".csv" onChange={handleFileChange} />
                                {formData.file && <span className="file-name">{formData.file.name}</span>}
                            </div>
                            <small>Columns: source, destination, message</small>
                        </div>

                        <div className="form-group">
                            <label className="checkbox-label">
                                <input
                                    type="checkbox"
                                    checked={formData.request_dlr}
                                    onChange={e => setFormData({ ...formData, request_dlr: e.target.checked })}
                                />
                                Request Delivery Reports
                            </label>
                        </div>

                        <div className="modal-actions">
                            <button className="btn btn-secondary" onClick={() => setShowModal(false)}>Cancel</button>
                            <button className="btn btn-primary" onClick={handleUpload} disabled={uploading}>
                                {uploading ? 'Uploading...' : '📤 Upload & Create'}
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
