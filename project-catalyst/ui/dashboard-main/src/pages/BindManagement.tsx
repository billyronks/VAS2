import React, { useState, useEffect } from 'react';

// --- Interfaces ---

interface SMPPConfig {
    addr: string;
    systemId: string;
    password: string;
    systemType: string;
    bindMode?: string; // transceiver, transmitter, receiver
}

interface HTTPConfig {
    url: string;
    headers?: Record<string, string>;
}

interface Connection {
    id?: string;
    name: string;
    protocol: 'HTTP' | 'SMPP';
    status: 'active' | 'inactive'; // Configured status
    smppConfig?: SMPPConfig;
    httpConfig?: HTTPConfig;
}

interface Operator {
    id: string;
    name: string;
    mcc: string;
    mnc: string;
    country: string;
    status: 'active' | 'inactive';
    connections: Connection[];
}

// Real-time status from /api/v1/connections
interface ConnectionStatus {
    id: string;
    name: string;
    type: string;
    status: string; // "UP", "DOWN", "CONNECTING"
    details: string;
    lastSeen: string;
}

interface FlatBind {
    operatorId: string;
    operatorName: string;
    connectionIndex: number;
    data: Connection;
    realTimeStatus?: ConnectionStatus; // Merged status
}

export default function BindManagementPage() {
    const [operators, setOperators] = useState<Operator[]>([]);
    const [statuses, setStatuses] = useState<Record<string, ConnectionStatus>>({});
    const [loading, setLoading] = useState(true);

    // "Add Bind" State
    const [isAddModalOpen, setAddModalOpen] = useState(false);
    const [newBindOpId, setNewBindOpId] = useState<string>("");
    const [newBindForm, setNewBindForm] = useState<Connection>({
        name: 'New Connection',
        protocol: 'SMPP',
        status: 'active',
        smppConfig: { addr: '', systemId: '', password: '', systemType: 'SMPP', bindMode: 'transceiver' }
    });

    // "Edit Bind" State
    const [isEditModalOpen, setEditModalOpen] = useState(false);
    const [editingBind, setEditingBind] = useState<FlatBind | null>(null);
    const [editForm, setEditForm] = useState<Connection | null>(null);

    const [saving, setSaving] = useState(false);

    useEffect(() => {
        fetchData();
        // Poll status every 10 seconds?
        const interval = setInterval(fetchStatuses, 10000);
        return () => clearInterval(interval);
    }, []);

    const fetchData = async () => {
        setLoading(true);
        await Promise.all([fetchOperators(), fetchStatuses()]);
        setLoading(false);
    };

    const fetchOperators = async () => {
        try {
            const res = await fetch('/api/v1/operators');
            const data = await res.json();
            if (Array.isArray(data)) setOperators(data);
        } catch (err) {
            console.error('Failed to fetch operators:', err);
        }
    };

    const fetchStatuses = async () => {
        try {
            const res = await fetch('/api/v1/connections');
            const data: ConnectionStatus[] = await res.json();
            if (Array.isArray(data)) {
                const map: Record<string, ConnectionStatus> = {};
                data.forEach(s => map[s.id] = s);
                setStatuses(map);
            }
        } catch (err) {
            console.error('Failed to fetch connection statuses:', err);
        }
    };

    // Flatten Logic with Status Merge
    const allBinds: FlatBind[] = operators.flatMap(op =>
        (op.connections || []).map((conn, idx) => ({
            operatorId: op.id,
            operatorName: op.name,
            connectionIndex: idx,
            data: conn,
            realTimeStatus: conn.id ? statuses[conn.id] : undefined
        }))
    );

    // --- Actions ---

    // 1. ADD BIND
    const openAddModal = () => {
        setNewBindForm({
            name: 'New Connection',
            protocol: 'SMPP',
            status: 'active',
            smppConfig: { addr: '', systemId: '', password: '', systemType: 'SMPP', bindMode: 'transceiver' }
        });
        // Select first operator by default if available
        if (operators.length > 0) setNewBindOpId(operators[0].id);
        setAddModalOpen(true);
    };

    const handleAddBind = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!newBindOpId) {
            alert("Please select an Operator");
            return;
        }

        setSaving(true);
        // Find OP, add connection, save
        const op = operators.find(o => o.id === newBindOpId);
        if (op) {
            const updatedOp = { ...op, connections: [...(op.connections || []), newBindForm] };
            await saveOperator(updatedOp);
            setAddModalOpen(false);
        }
        setSaving(false);
    };

    // 2. EDIT BIND
    const openEditModal = (bind: FlatBind) => {
        setEditingBind(bind);
        setEditForm(JSON.parse(JSON.stringify(bind.data)));
        setEditModalOpen(true);
    };

    const handleEditSave = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!editingBind || !editForm) return;

        setSaving(true);
        await updateOperatorConnection(editingBind.operatorId, editingBind.connectionIndex, editForm);
        setSaving(false);
        setEditModalOpen(false);
        setEditingBind(null);
    };

    // 3. RECONNECT / UPDATE Helpers
    const handleReconnect = async (bind: FlatBind) => {
        const confirm = window.confirm(`Trigger rebind for ${bind.data.name}?`);
        if (!confirm) return;
        await updateOperatorConnection(bind.operatorId, bind.connectionIndex, bind.data);
    };

    const updateOperatorConnection = async (opId: string, connIdx: number, updatedConn: Connection) => {
        const op = operators.find(o => o.id === opId);
        if (!op) return;
        const updatedOp = { ...op, connections: [...(op.connections || [])] };
        updatedOp.connections[connIdx] = updatedConn;
        await saveOperator(updatedOp);
    };

    const handleDelete = async (bind: FlatBind) => {
        if (!window.confirm(`Are you sure you want to DELETE ${bind.data.name}? This cannot be undone.`)) return;

        const op = operators.find(o => o.id === bind.operatorId);
        if (!op) return;

        // Remove from connections array
        const updatedConnections = [...(op.connections || [])];
        updatedConnections.splice(bind.connectionIndex, 1);

        const updatedOp = { ...op, connections: updatedConnections };
        await saveOperator(updatedOp);
    };

    const handleDisconnect = async (bind: FlatBind) => {
        if (!window.confirm(`Disconnect ${bind.data.name}?`)) return;

        const updatedConn = { ...bind.data, status: 'inactive' } as Connection; // Force cast if needed
        await updateOperatorConnection(bind.operatorId, bind.connectionIndex, updatedConn);
    };

    const saveOperator = async (op: Operator) => {
        try {
            const res = await fetch('/api/v1/operators', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(op)
            });
            if (res.ok) {
                await fetchOperators(); // Refresh config
                // Wait a sec for backend to sync changes then refresh status
                setTimeout(fetchStatuses, 1000);
            } else {
                alert('Failed to save changes');
            }
        } catch (err) {
            console.error(err);
            alert('Error saving changes');
        }
    };

    // --- Render Helpers ---

    const renderStatusBadge = (bind: FlatBind) => {
        // Preference: Real-time status > Configured status
        // If configured as "inactive", it's DISABLED.
        if (bind.data.status === 'inactive') {
            return <span className="badge badge-gray">Inactive (Disabled)</span>;
        }

        // If configured active, check real-time
        if (bind.realTimeStatus) {
            const rt = bind.realTimeStatus.status; // UP, DOWN, CONNECTING
            let color = 'badge-gray';
            if (rt === 'UP') color = 'badge-green';
            else if (rt === 'DOWN') color = 'badge-red';
            else if (rt === 'CONNECTING') color = 'badge-yellow';

            return (
                <div style={{ display: 'flex', flexDirection: 'column', gap: '2px' }}>
                    <span className={`badge ${color}`}>{rt}</span>
                    {bind.realTimeStatus.details && (
                        <span style={{ fontSize: '0.7rem', color: '#666' }}>{bind.realTimeStatus.details}</span>
                    )}
                </div>
            );
        }

        // Fallback if no RT status found (fetched) but config is active
        return <span className="badge badge-yellow">Unknown (Active)</span>;
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">Bind Management</h1>
                    <p className="page-subtitle">Manage all SMPP & HTTP connections across networks</p>
                </div>
                <div style={{ display: 'flex', gap: '1rem' }}>
                    <button className="btn btn-secondary" onClick={fetchData} disabled={loading}>
                        Refresh
                    </button>
                    <button className="btn btn-primary" onClick={openAddModal}>
                        + Add Bind
                    </button>
                </div>
            </header>

            <div className="card">
                {loading && operators.length === 0 ? (
                    <div style={{ padding: '2rem', textAlign: 'center' }}>Loading...</div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Bind Name</th>
                                <th>Protocol</th>
                                <th>Network (Operator)</th>
                                <th>Real-Time Status</th>
                                <th>Config</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {allBinds.length === 0 ? (
                                <tr>
                                    <td colSpan={6} style={{ textAlign: 'center', padding: '2rem', color: '#888' }}>
                                        No binds found. Click "+ Add Bind" to create one.
                                    </td>
                                </tr>
                            ) : (
                                allBinds.map((bind, i) => (
                                    <tr key={`${bind.operatorId}-${i}`}>
                                        <td style={{ fontWeight: 600 }}>{bind.data.name}</td>
                                        <td>
                                            <span className={`badge ${bind.data.protocol === 'SMPP' ? 'badge-blue' : 'badge-gray'}`}>
                                                {bind.data.protocol}
                                            </span>
                                        </td>
                                        <td>{bind.operatorName}</td>
                                        <td>{renderStatusBadge(bind)}</td>
                                        <td style={{ fontSize: '0.85rem', fontFamily: 'monospace', maxWidth: '200px', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                            {bind.data.protocol === 'SMPP'
                                                ? `${bind.data.smppConfig?.systemId}@${bind.data.smppConfig?.addr}`
                                                : bind.data.httpConfig?.url}
                                        </td>
                                        <td>
                                            <div style={{ display: 'flex', gap: '0.5rem' }}>
                                                <button
                                                    className="btn btn-secondary"
                                                    style={{ padding: '0.25rem 0.5rem', fontSize: '0.8rem' }}
                                                    onClick={() => openEditModal(bind)}
                                                >
                                                    Edit
                                                </button>
                                                <button
                                                    className="btn btn-secondary"
                                                    style={{ padding: '0.25rem 0.5rem', fontSize: '0.8rem', borderColor: '#f0ad4e', color: '#f0ad4e' }}
                                                    onClick={() => handleReconnect(bind)}
                                                    title="Trigger Re-sync"
                                                >
                                                    Reconnect
                                                </button>
                                                <button
                                                    className="btn btn-secondary"
                                                    style={{ padding: '0.25rem 0.5rem', fontSize: '0.8rem', borderColor: '#f0ad4e', color: '#f0ad4e' }}
                                                    onClick={() => handleDisconnect(bind)}
                                                    title="Set Inactive"
                                                >
                                                    Disc.
                                                </button>
                                                <button
                                                    className="btn btn-secondary"
                                                    style={{ padding: '0.25rem 0.5rem', fontSize: '0.8rem', borderColor: '#d9534f', color: '#d9534f' }}
                                                    onClick={() => handleDelete(bind)}
                                                    title="Permanently Delete"
                                                >
                                                    Del
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                )}
            </div>

            {/* ADD MODAL */}
            {isAddModalOpen && (
                <div className="modal-overlay" onClick={() => setAddModalOpen(false)}>
                    <div className="modal-content" onClick={e => e.stopPropagation()} style={{ maxWidth: '500px' }}>
                        <div className="modal-header">
                            <h3>Add New Bind</h3>
                            <button className="modal-close" onClick={() => setAddModalOpen(false)}>&times;</button>
                        </div>
                        <form onSubmit={handleAddBind}>
                            <div className="modal-body">
                                <div className="form-group">
                                    <label>Network Operator</label>
                                    <select
                                        className="form-input"
                                        value={newBindOpId}
                                        onChange={e => setNewBindOpId(e.target.value)}
                                        required
                                    >
                                        <option value="" disabled>Select Operator...</option>
                                        {operators.map(op => (
                                            <option key={op.id} value={op.id}>{op.name} ({op.country})</option>
                                        ))}
                                    </select>
                                </div>

                                {/* Reusing a simplified ConnectionConfigForm-like structure here manually for speed */}
                                <div className="form-group">
                                    <label>Bind Name</label>
                                    <input
                                        className="form-input"
                                        value={newBindForm.name}
                                        onChange={e => setNewBindForm({ ...newBindForm, name: e.target.value })}
                                        required
                                        placeholder="e.g. Transactional Route"
                                    />
                                </div>

                                <div className="form-group">
                                    <label>Protocol</label>
                                    <select
                                        className="form-input"
                                        value={newBindForm.protocol}
                                        onChange={e => {
                                            const proto = e.target.value as 'SMPP' | 'HTTP';
                                            setNewBindForm({
                                                ...newBindForm,
                                                protocol: proto,
                                                smppConfig: proto === 'SMPP' ? { addr: '', systemId: '', password: '', systemType: 'SMPP', bindMode: 'transceiver' } : undefined,
                                                httpConfig: proto === 'HTTP' ? { url: '' } : undefined
                                            });
                                        }}
                                    >
                                        <option value="SMPP">SMPP</option>
                                        <option value="HTTP">HTTP</option>
                                    </select>
                                </div>

                                {newBindForm.protocol === 'SMPP' && newBindForm.smppConfig && (
                                    <div style={{ background: 'rgba(255,255,255,0.05)', padding: '1rem', borderRadius: '6px', border: '1px solid rgba(255,255,255,0.1)' }}>
                                        <div className="form-group">
                                            <label>Host:Port</label>
                                            <input className="form-input" value={newBindForm.smppConfig.addr} onChange={e => setNewBindForm({ ...newBindForm, smppConfig: { ...newBindForm.smppConfig!, addr: e.target.value } })} required placeholder="smpp-sim:2775" />
                                        </div>
                                        <div className="form-group">
                                            <label>Bind Mode</label>
                                            <select
                                                className="form-input"
                                                value={newBindForm.smppConfig.bindMode || 'transceiver'}
                                                onChange={e => setNewBindForm({ ...newBindForm, smppConfig: { ...newBindForm.smppConfig!, bindMode: e.target.value } })}
                                            >
                                                <option value="transceiver">Transceiver</option>
                                                <option value="transmitter">Transmitter</option>
                                                <option value="receiver">Receiver</option>
                                            </select>
                                        </div>
                                        <div className="form-group">
                                            <label>System ID</label>
                                            <input className="form-input" value={newBindForm.smppConfig.systemId} onChange={e => setNewBindForm({ ...newBindForm, smppConfig: { ...newBindForm.smppConfig!, systemId: e.target.value } })} required />
                                        </div>
                                        <div className="form-group">
                                            <label>Password</label>
                                            <input className="form-input" type="password" value={newBindForm.smppConfig.password} onChange={e => setNewBindForm({ ...newBindForm, smppConfig: { ...newBindForm.smppConfig!, password: e.target.value } })} required />
                                        </div>
                                    </div>
                                )}
                                {newBindForm.protocol === 'HTTP' && newBindForm.httpConfig && (
                                    <div style={{ background: 'rgba(255,255,255,0.05)', padding: '1rem', borderRadius: '6px', border: '1px solid rgba(255,255,255,0.1)' }}>
                                        <div className="form-group">
                                            <label>Target URL</label>
                                            <input className="form-input" value={newBindForm.httpConfig.url} onChange={e => setNewBindForm({ ...newBindForm, httpConfig: { ...newBindForm.httpConfig!, url: e.target.value } })} required />
                                        </div>
                                    </div>
                                )}

                                <div className="form-group" style={{ marginTop: '1rem' }}>
                                    <label>Status</label>
                                    <select
                                        className="form-input"
                                        value={newBindForm.status}
                                        onChange={e => setNewBindForm({ ...newBindForm, status: e.target.value as 'active' | 'inactive' })}
                                    >
                                        <option value="active">Active</option>
                                        <option value="inactive">Inactive</option>
                                    </select>
                                </div>
                            </div>
                            <div className="modal-footer">
                                <button type="button" className="btn btn-secondary" onClick={() => setAddModalOpen(false)}>Cancel</button>
                                <button type="submit" className="btn btn-primary" disabled={saving}>
                                    {saving ? 'Creating...' : 'Create Bind'}
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            {/* EDIT MODAL (Re-use similar form structure) */}
            {isEditModalOpen && editForm && (
                <div className="modal-overlay" onClick={() => setEditModalOpen(false)}>
                    <div className="modal-content" onClick={e => e.stopPropagation()} style={{ maxWidth: '500px' }}>
                        <div className="modal-header">
                            <h3>Edit Bind: {editForm.name}</h3>
                            <button className="modal-close" onClick={() => setEditModalOpen(false)}>&times;</button>
                        </div>
                        <form onSubmit={handleEditSave}>
                            <div className="modal-body">

                                <div className="form-group">
                                    <label>Bind Name</label>
                                    <input
                                        className="form-input"
                                        value={editForm.name}
                                        onChange={e => setEditForm({ ...editForm, name: e.target.value })}
                                        required
                                    />
                                </div>

                                <div className="form-group">
                                    <label>Protocol</label>
                                    <select
                                        className="form-input"
                                        value={editForm.protocol}
                                        onChange={e => {
                                            const newProto = e.target.value as 'SMPP' | 'HTTP';
                                            if (newProto === 'SMPP') {
                                                setEditForm({
                                                    ...editForm,
                                                    protocol: newProto,
                                                    smppConfig: editForm.smppConfig || { addr: '', systemId: '', password: '', systemType: 'SMPP', bindMode: 'transceiver' },
                                                    httpConfig: undefined
                                                });
                                            } else {
                                                setEditForm({
                                                    ...editForm,
                                                    protocol: newProto,
                                                    httpConfig: editForm.httpConfig || { url: '' },
                                                    smppConfig: undefined
                                                });
                                            }
                                        }}
                                    >
                                        <option value="SMPP">SMPP</option>
                                        <option value="HTTP">HTTP</option>
                                    </select>
                                </div>

                                {/* Protocol Specific Config */}
                                {editForm.protocol === 'SMPP' && editForm.smppConfig && (
                                    <div style={{ background: 'rgba(255,255,255,0.05)', padding: '1rem', borderRadius: '6px', border: '1px solid rgba(255,255,255,0.1)' }}>
                                        <div className="form-group">
                                            <label>Host:Port (Addr)</label>
                                            <input
                                                className="form-input"
                                                value={editForm.smppConfig.addr}
                                                onChange={e => setEditForm({
                                                    ...editForm,
                                                    smppConfig: { ...editForm.smppConfig!, addr: e.target.value }
                                                })}
                                                placeholder="127.0.0.1:2775"
                                            />
                                        </div>
                                        <div className="form-group">
                                            <label>Bind Mode</label>
                                            <select
                                                className="form-input"
                                                value={editForm.smppConfig.bindMode || 'transceiver'}
                                                onChange={e => setEditForm({
                                                    ...editForm,
                                                    smppConfig: { ...editForm.smppConfig!, bindMode: e.target.value }
                                                })}
                                            >
                                                <option value="transceiver">Transceiver</option>
                                                <option value="transmitter">Transmitter</option>
                                                <option value="receiver">Receiver</option>
                                            </select>
                                        </div>
                                        <div className="form-group">
                                            <label>System ID (Username)</label>
                                            <input
                                                className="form-input"
                                                value={editForm.smppConfig.systemId}
                                                onChange={e => setEditForm({
                                                    ...editForm,
                                                    smppConfig: { ...editForm.smppConfig!, systemId: e.target.value }
                                                })}
                                            />
                                        </div>
                                        <div className="form-group">
                                            <label>Password</label>
                                            <input
                                                className="form-input"
                                                type="password"
                                                value={editForm.smppConfig.password}
                                                onChange={e => setEditForm({
                                                    ...editForm,
                                                    smppConfig: { ...editForm.smppConfig!, password: e.target.value }
                                                })}
                                            />
                                        </div>
                                        <div className="form-group">
                                            <label>System Type</label>
                                            <input
                                                className="form-input"
                                                value={editForm.smppConfig.systemType}
                                                onChange={e => setEditForm({
                                                    ...editForm,
                                                    smppConfig: { ...editForm.smppConfig!, systemType: e.target.value }
                                                })}
                                                placeholder="SMPP"
                                            />
                                        </div>
                                    </div>
                                )}

                                {editForm.protocol === 'HTTP' && editForm.httpConfig && (
                                    <div style={{ background: 'rgba(255,255,255,0.05)', padding: '1rem', borderRadius: '6px', border: '1px solid rgba(255,255,255,0.1)' }}>
                                        <div className="form-group">
                                            <label>Target URL</label>
                                            <input
                                                className="form-input"
                                                value={editForm.httpConfig.url}
                                                onChange={e => setEditForm({
                                                    ...editForm,
                                                    httpConfig: { ...editForm.httpConfig!, url: e.target.value }
                                                })}
                                                placeholder="https://example.com/callback"
                                            />
                                        </div>
                                    </div>
                                )}

                                <div className="form-group" style={{ marginTop: '1rem' }}>
                                    <label>Status (Config)</label>
                                    <select
                                        className="form-input"
                                        value={editForm.status}
                                        onChange={e => setEditForm({ ...editForm, status: e.target.value as 'active' | 'inactive' })}
                                    >
                                        <option value="active">Active</option>
                                        <option value="inactive">Inactive</option>
                                    </select>
                                </div>

                            </div>
                            <div className="modal-footer">
                                <button type="button" className="btn btn-secondary" onClick={() => setEditModalOpen(false)}>Cancel</button>
                                <button type="submit" className="btn btn-primary" disabled={saving}>
                                    {saving ? 'Saving...' : 'Save Changes'}
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}
