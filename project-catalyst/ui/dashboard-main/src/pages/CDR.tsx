import React, { useState, useEffect } from 'react';
import './pages.css';

interface CDRRecord {
    message_id: string;
    type: 'MESSAGE' | 'DLR';
    source_addr: string;
    dest_addr: string;
    origin_network_id: number;
    dest_network_id: number;
    status: string;
    error_code: number;
    charge_amount: number;
    created_at: string;
}

export default function CDRPage() {
    const [records, setRecords] = useState<CDRRecord[]>([]);
    const [loading, setLoading] = useState(true);
    const [filters, setFilters] = useState({
        status: '',
        type: '',
        date_from: '',
        date_to: ''
    });
    const [stats, setStats] = useState({
        total: 0,
        delivered: 0,
        failed: 0,
        revenue: 0
    });

    useEffect(() => {
        fetchCDRs();
        const interval = setInterval(fetchCDRs, 10000);
        return () => clearInterval(interval);
    }, [filters]);

    const fetchCDRs = async () => {
        try {
            const params = new URLSearchParams();
            if (filters.status) params.append('status', filters.status);
            if (filters.type) params.append('type', filters.type);
            if (filters.date_from) params.append('from', filters.date_from);
            if (filters.date_to) params.append('to', filters.date_to);

            const res = await fetch(`/api/v1/cdrs?${params.toString()}`);
            if (res.ok) {
                const data = await res.json();
                setRecords(data.records || []);
                setStats({
                    total: data.total || 0,
                    delivered: data.delivered || 0,
                    failed: data.failed || 0,
                    revenue: data.revenue || 0
                });
            }
        } catch (err) {
            console.error('Failed to fetch CDRs:', err);
        } finally {
            setLoading(false);
        }
    };

    const getStatusBadge = (status: string) => {
        const colors: Record<string, string> = {
            'DELIVRD': 'var(--green)',
            'ACCEPTED': 'var(--blue)',
            'SUBMITTED': 'var(--cyan)',
            'UNDELIV': 'var(--red)',
            'EXPIRED': 'var(--yellow)',
            'REJECTD': 'var(--red)',
            'UNKNOWN': 'var(--text-muted)'
        };
        return colors[status] || 'var(--text-muted)';
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">📋 CDR Records</h1>
                    <p className="page-subtitle">Call Detail Records - Message & Delivery Status History</p>
                </div>
                <button className="btn btn-secondary" onClick={() => window.open('/api/v1/cdrs/export?format=csv')}>
                    📥 Export CSV
                </button>
            </header>

            {/* Stats Cards */}
            <div className="stats-row">
                <div className="stat-card">
                    <div className="stat-label">Total Records</div>
                    <div className="stat-value">{stats.total.toLocaleString()}</div>
                </div>
                <div className="stat-card stat-success">
                    <div className="stat-label">Delivered</div>
                    <div className="stat-value">{stats.delivered.toLocaleString()}</div>
                </div>
                <div className="stat-card stat-danger">
                    <div className="stat-label">Failed</div>
                    <div className="stat-value">{stats.failed.toLocaleString()}</div>
                </div>
                <div className="stat-card stat-info">
                    <div className="stat-label">Revenue</div>
                    <div className="stat-value">₦{stats.revenue.toLocaleString()}</div>
                </div>
            </div>

            {/* Filters */}
            <div className="card filters-card">
                <div className="filters-row">
                    <div className="filter-group">
                        <label>Status</label>
                        <select value={filters.status} onChange={e => setFilters({ ...filters, status: e.target.value })}>
                            <option value="">All Statuses</option>
                            <option value="DELIVRD">Delivered</option>
                            <option value="UNDELIV">Undelivered</option>
                            <option value="EXPIRED">Expired</option>
                            <option value="ACCEPTED">Accepted</option>
                            <option value="REJECTD">Rejected</option>
                        </select>
                    </div>
                    <div className="filter-group">
                        <label>Type</label>
                        <select value={filters.type} onChange={e => setFilters({ ...filters, type: e.target.value })}>
                            <option value="">All Types</option>
                            <option value="MESSAGE">Message</option>
                            <option value="DLR">Delivery Report</option>
                        </select>
                    </div>
                    <div className="filter-group">
                        <label>From Date</label>
                        <input type="date" value={filters.date_from} onChange={e => setFilters({ ...filters, date_from: e.target.value })} />
                    </div>
                    <div className="filter-group">
                        <label>To Date</label>
                        <input type="date" value={filters.date_to} onChange={e => setFilters({ ...filters, date_to: e.target.value })} />
                    </div>
                    <button className="btn btn-primary" onClick={fetchCDRs}>🔍 Search</button>
                </div>
            </div>

            {/* CDR Table */}
            <div className="card">
                {loading ? (
                    <div className="loading-state">Loading CDR records...</div>
                ) : records.length === 0 ? (
                    <div className="empty-state">
                        <p>No CDR records found</p>
                        <small>Records are generated when messages are sent through the SMSC</small>
                    </div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Time</th>
                                <th>Message ID</th>
                                <th>Type</th>
                                <th>From</th>
                                <th>To</th>
                                <th>Status</th>
                                <th>Error</th>
                                <th>Charge</th>
                            </tr>
                        </thead>
                        <tbody>
                            {records.map((cdr, i) => (
                                <tr key={i}>
                                    <td style={{ fontFamily: 'monospace', fontSize: '0.85em' }}>
                                        {new Date(cdr.created_at).toLocaleString()}
                                    </td>
                                    <td style={{ fontFamily: 'monospace', fontSize: '0.8em', maxWidth: '120px', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                                        {cdr.message_id}
                                    </td>
                                    <td>
                                        <span className={`badge ${cdr.type === 'MESSAGE' ? 'badge-blue' : 'badge-purple'}`}>
                                            {cdr.type}
                                        </span>
                                    </td>
                                    <td>{cdr.source_addr}</td>
                                    <td>{cdr.dest_addr}</td>
                                    <td>
                                        <span className="badge" style={{ backgroundColor: getStatusBadge(cdr.status), color: '#fff' }}>
                                            {cdr.status}
                                        </span>
                                    </td>
                                    <td style={{ color: cdr.error_code ? 'var(--red)' : 'var(--text-muted)', fontFamily: 'monospace' }}>
                                        {cdr.error_code || '-'}
                                    </td>
                                    <td style={{ color: 'var(--green)', fontWeight: 500 }}>
                                        {cdr.charge_amount > 0 ? `₦${cdr.charge_amount.toFixed(2)}` : '-'}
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
