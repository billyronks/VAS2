import React, { useState, useEffect } from 'react';

interface ServiceProfile {
    id: string;
    name: string;
    shortcode: string;
    telcos: string[];
    flowId?: string;
    externalUrl?: string;
    tenantId: string;
    createdAt: string;
}

export default function ServicesPage() {
    const [services, setServices] = useState<ServiceProfile[]>([]);
    const [loading, setLoading] = useState(true);
    const [isModalOpen, setIsModalOpen] = useState(false);

    // Form State
    const [formData, setFormData] = useState({
        name: '',
        shortcode: '',
        routingType: 'flow' as 'flow' | 'external',
        flowId: '',
        externalUrl: '',
        telcos: [] as string[]
    });

    const [availableOperators, setAvailableOperators] = useState<{ id: string; name: string }[]>([]);

    const [isEditing, setIsEditing] = useState(false);

    useEffect(() => {
        fetchServices();
        fetchOperators();
    }, []);

    const fetchOperators = async () => {
        try {
            const res = await fetch('/api/v1/operators');
            if (res.ok) {
                const data = await res.json();
                setAvailableOperators(data || []);
            }
        } catch (err) {
            console.error('Failed to fetch operators:', err);
        }
    };

    const fetchServices = async () => {
        try {
            const res = await fetch('/api/v1/sdp/services', { credentials: 'include' });
            if (res.ok) {
                const data = await res.json();
                const mappedServices = (data.services || []).map((svc: any) => ({
                    id: svc.serviceCode,
                    name: svc.name,
                    shortcode: svc.serviceCode,
                    telcos: svc.telcos || [],
                    tenantId: 'default',
                    createdAt: new Date().toISOString(), // Mock
                    flowId: svc.flowId || '',
                    externalUrl: svc.targetUrl || ''
                }));
                setServices(mappedServices);
            }
        } catch (err) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    const openCreateModal = () => {
        setIsEditing(false);
        setFormData({ name: '', shortcode: '', routingType: 'flow', flowId: '', externalUrl: '', telcos: [] });
        setIsModalOpen(true);
    };

    const handleEdit = (svc: ServiceProfile) => {
        setIsEditing(true);
        setFormData({
            name: svc.name,
            shortcode: svc.shortcode,
            routingType: svc.externalUrl ? 'external' : 'flow',
            flowId: svc.flowId || '',
            externalUrl: svc.externalUrl || '',
            telcos: svc.telcos
        });
        setIsModalOpen(true);
    };

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        try {
            const payload: any = {
                name: formData.name,
                serviceCode: formData.shortcode, // Backend expects serviceCode
                telcos: formData.telcos,
                tenantId: 'tenant-admin-001',
                createdAt: new Date().toISOString(),
                type: formData.routingType === 'flow' ? 'visual' : 'remote' // Backend expects type
            };

            if (formData.routingType === 'flow') {
                payload.flowId = formData.flowId;
                payload.targetUrl = ""; // Clear targetUrl if switching to flow
            } else {
                payload.targetUrl = formData.externalUrl; // Backend expects targetUrl
                payload.flowId = ""; // Clear flowId if switching to remote
            }

            const res = await fetch('/api/v1/sdp/services', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                credentials: 'include',
                body: JSON.stringify(payload)
            });

            if (res.ok) {
                setIsModalOpen(false);
                fetchServices();
                setFormData({ name: '', shortcode: '', routingType: 'flow', flowId: '', externalUrl: '', telcos: [] });
            } else {
                alert('Failed to save service');
            }
        } catch (err) {
            console.error(err);
        }
    };

    const toggleTelco = (telco: string) => {
        setFormData(prev => {
            if (prev.telcos.includes(telco)) {
                return { ...prev, telcos: prev.telcos.filter(t => t !== telco) };
            } else {
                return { ...prev, telcos: [...prev.telcos, telco] };
            }
        });
    };

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">Service Registry</h1>
                    <p className="page-subtitle">Manage USSD and Voice service routing configurations</p>
                </div>
                <button className="btn btn-primary" onClick={openCreateModal}>
                    + New Service
                </button>
            </header>

            <div className="card">
                {loading ? (
                    <div style={{ padding: '2rem', textAlign: 'center' }}>Loading...</div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Service Name</th>
                                <th>Shortcode</th>
                                <th>Networks</th>
                                <th>Routing</th>
                                <th>Created</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {services.length === 0 ? (
                                <tr>
                                    <td colSpan={6} style={{ textAlign: 'center', padding: '2rem' }}>
                                        No services registered yet.
                                    </td>
                                </tr>
                            ) : (
                                services.map(svc => (
                                    <tr key={svc.id}>
                                        <td style={{ fontWeight: 500 }}>{svc.name}</td>
                                        <td style={{ fontFamily: 'monospace', color: 'var(--primary-color)' }}>{svc.shortcode}</td>
                                        <td>
                                            <div style={{ display: 'flex', gap: '0.5rem', flexWrap: 'wrap' }}>
                                                {svc.telcos?.map(telco => (
                                                    <span key={telco} className="badge badge-blue" style={{ fontSize: '0.75rem' }}>
                                                        {telco}
                                                    </span>
                                                ))}
                                            </div>
                                        </td>
                                        <td>
                                            {svc.flowId ? (
                                                <span className="badge badge-green">Flow: {svc.flowId}</span>
                                            ) : svc.externalUrl ? (
                                                <span className="badge badge-yellow" title={svc.externalUrl}>External URL</span>
                                            ) : (
                                                <span className="badge">Not Configured</span>
                                            )}
                                        </td>
                                        <td style={{ color: 'var(--text-muted)', fontSize: '0.875rem' }}>
                                            {new Date(svc.createdAt).toLocaleDateString()}
                                        </td>
                                        <td>
                                            <button
                                                className="btn btn-sm"
                                                style={{ background: 'transparent', border: '1px solid var(--border-color)', color: 'var(--text-color)' }}
                                                onClick={() => handleEdit(svc)}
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
                <div className="modal-overlay" onClick={() => setIsModalOpen(false)}>
                    <div className="modal-content" onClick={e => e.stopPropagation()}>
                        <div className="modal-header">
                            <h3>{isEditing ? 'Edit Service' : 'Onboard New Service'}</h3>
                            <button className="modal-close" onClick={() => setIsModalOpen(false)}>&times;</button>
                        </div>
                        <form onSubmit={handleCreate}>
                            <div className="modal-body">
                                <div className="form-group">
                                    <label>Service Name</label>
                                    <input
                                        type="text"
                                        className="form-input"
                                        placeholder="e.g. Betting Service Check"
                                        value={formData.name}
                                        onChange={e => setFormData({ ...formData, name: e.target.value })}
                                        required
                                    />
                                </div>
                                <div className="form-group">
                                    <label>Shortcode</label>
                                    <input
                                        type="text"
                                        className="form-input"
                                        placeholder="e.g. *555#"
                                        value={formData.shortcode}
                                        onChange={e => setFormData({ ...formData, shortcode: e.target.value })}
                                        required
                                        disabled={isEditing}
                                        style={isEditing ? { opacity: 0.7, cursor: 'not-allowed' } : {}}
                                    />
                                    {isEditing && <small style={{ color: 'var(--text-muted)' }}>Shortcode cannot be changed.</small>}
                                </div>

                                <div className="form-group">
                                    <label>Routing Type</label>
                                    <div style={{ display: 'flex', gap: '1rem', marginTop: '0.5rem' }}>
                                        <label style={{ display: 'flex', alignItems: 'center', cursor: 'pointer' }}>
                                            <input
                                                type="radio"
                                                name="routingType"
                                                value="flow"
                                                checked={formData.routingType === 'flow'}
                                                onChange={() => setFormData({ ...formData, routingType: 'flow' })}
                                                style={{ marginRight: '0.5rem' }}
                                            />
                                            Internal Flow (Visual Logic)
                                        </label>
                                        <label style={{ display: 'flex', alignItems: 'center', cursor: 'pointer' }}>
                                            <input
                                                type="radio"
                                                name="routingType"
                                                value="external"
                                                checked={formData.routingType === 'external'}
                                                onChange={() => setFormData({ ...formData, routingType: 'external' })}
                                                style={{ marginRight: '0.5rem' }}
                                            />
                                            External URL
                                        </label>
                                    </div>
                                </div>

                                {formData.routingType === 'flow' ? (
                                    <div className="form-group">
                                        <label>Flow ID (Logic)</label>
                                        <input
                                            type="text"
                                            className="form-input"
                                            placeholder="e.g. flow-br-ussd-test"
                                            value={formData.flowId}
                                            onChange={e => setFormData({ ...formData, flowId: e.target.value })}
                                            required
                                        />
                                        <small style={{ color: 'var(--text-muted)' }}>ID of the Visual Workflow to execute</small>
                                    </div>
                                ) : (
                                    <div className="form-group">
                                        <label>External URL</label>
                                        <input
                                            type="url"
                                            className="form-input"
                                            placeholder="https://your-app.com/ussd-handler"
                                            value={formData.externalUrl}
                                            onChange={e => setFormData({ ...formData, externalUrl: e.target.value })}
                                            required
                                        />
                                        <small style={{ color: 'var(--text-muted)' }}>All USSD requests will be forwarded to this URL</small>
                                    </div>
                                )}

                                <div className="form-group">
                                    <label style={{ marginBottom: '0.5rem', display: 'block' }}>Supported Networks</label>
                                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '0.5rem' }}>
                                        {availableOperators.map(op => (
                                            <label key={op.id} style={{ display: 'flex', alignItems: 'center', cursor: 'pointer', padding: '0.5rem', background: 'rgba(255,255,255,0.05)', borderRadius: '4px' }}>
                                                <input
                                                    type="radio"
                                                    name="operator"
                                                    checked={formData.telcos.includes(op.name)}
                                                    onChange={() => setFormData({ ...formData, telcos: [op.name] })}
                                                    style={{ marginRight: '0.5rem' }}
                                                />
                                                {op.name}
                                            </label>
                                        ))}
                                    </div>
                                </div>
                            </div>
                            <div className="modal-footer">
                                <button type="button" className="btn btn-secondary" onClick={() => setIsModalOpen(false)}>Cancel</button>
                                <button type="submit" className="btn btn-primary">{isEditing ? 'Update Service' : 'Create Service'}</button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
}

