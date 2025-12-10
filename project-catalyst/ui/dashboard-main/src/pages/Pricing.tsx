import React, { useEffect, useState } from 'react';
import { OCS_API_URL } from '../config';
import './Tokens.css';

interface RatingRule {
    rule_id: string;
    service_type: string;
    pricing_model: string;
    base_rate: string;
    currency: string;
    priority: number;
}

export default function PricingPage() {
    const [rules, setRules] = useState<RatingRule[]>([]);
    const [loading, setLoading] = useState(false);
    const [showModal, setShowModal] = useState(false);

    // New Rule Form
    const [newRule, setNewRule] = useState({
        service_type: 'data',
        pricing_model: 'flat',
        base_rate: '0.10',
        currency: 'USD',
        priority: 1
    });

    const fetchRules = async () => {
        setLoading(true);
        try {
            const res = await fetch(`${OCS_API_URL}/api/v1/ocs/rating/rules`);
            if (!res.ok) throw new Error('Failed to fetch rules');
            const data = await res.json();
            setRules(data.rules || []);
        } catch (e) {
            console.error(e);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchRules();
    }, []);

    const handleCreateRule = async () => {
        try {
            const res = await fetch(`${OCS_API_URL}/api/v1/ocs/rating/rule`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({
                    service_type: newRule.service_type,
                    pricing_model: newRule.pricing_model,
                    base_rate: newRule.base_rate,
                    currency: newRule.currency,
                    priority: Number(newRule.priority)
                })
            });
            if (!res.ok) throw new Error('Failed to create rule');
            setShowModal(false);
            fetchRules();
        } catch (e) {
            alert('Error creating rule');
        }
    };

    return (
        <div>
            <h1>Pricing Management</h1>
            <div className="card">
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '15px' }}>
                    <h2>Rating Rules</h2>
                    <button onClick={() => setShowModal(true)} style={{ backgroundColor: '#4caf50', color: 'white', padding: '8px 16px', border: 'none', borderRadius: '4px', cursor: 'pointer' }}>
                        + Add Rule
                    </button>
                </div>
                {loading ? <p>Loading...</p> : (
                    <table className="table" style={{ width: '100%', textAlign: 'left' }}>
                        <thead>
                            <tr>
                                <th>ID</th>
                                <th>Service</th>
                                <th>Model</th>
                                <th>Rate</th>
                                <th>Priority</th>
                            </tr>
                        </thead>
                        <tbody>
                            {rules.map((r) => (
                                <tr key={r.rule_id} style={{ borderBottom: '1px solid #eee' }}>
                                    <td style={{ padding: '10px' }}>{r.rule_id}</td>
                                    <td>
                                        <span style={{
                                            padding: '4px 8px',
                                            borderRadius: '4px',
                                            backgroundColor: r.service_type === 'data' ? '#e3f2fd' : '#fff3e0',
                                            color: r.service_type === 'data' ? '#1565c0' : '#ef6c00'
                                        }}>
                                            {r.service_type.toUpperCase()}
                                        </span>
                                    </td>
                                    <td>{r.pricing_model}</td>
                                    <td>{r.base_rate} {r.currency}</td>
                                    <td>{r.priority}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </div>

            {showModal && (
                <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                    <div style={{ backgroundColor: 'white', padding: '20px', borderRadius: '8px', width: '400px' }}>
                        <h3>Add Pricing Rule</h3>
                        <div className="form-group">
                            <label>Service Type</label>
                            <select value={newRule.service_type} onChange={e => setNewRule({ ...newRule, service_type: e.target.value })}>
                                <option value="data">Data</option>
                                <option value="voice">Voice</option>
                                <option value="sms">SMS</option>
                            </select>
                        </div>
                        <div className="form-group">
                            <label>Model</label>
                            <select value={newRule.pricing_model} onChange={e => setNewRule({ ...newRule, pricing_model: e.target.value })}>
                                <option value="flat">Flat Rate</option>
                                <option value="tiered">Tiered</option>
                            </select>
                        </div>
                        <div className="form-group">
                            <label>Base Rate</label>
                            <input value={newRule.base_rate} onChange={e => setNewRule({ ...newRule, base_rate: e.target.value })} placeholder="0.10" />
                        </div>
                        <div style={{ marginTop: '20px', display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
                            <button onClick={() => setShowModal(false)}>Cancel</button>
                            <button onClick={handleCreateRule} style={{ backgroundColor: '#2196f3', color: 'white' }}>Save</button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
