import React, { useEffect, useState } from 'react';
import { OCS_API_URL } from '../config';
import './Tokens.css';

interface Subscriber {
    account_id: string;
    subscriber_id: string;
    main_balance: string;
    bonus_balance: string;
    promotional_balance: string;
    currency: string;
    status: string;
    expiry_date: string;
}

interface Session {
    SessionID: string;
    ServiceType: string;
    QuotaUsed: string;
    AmountCharged: string;
    Status: string;
    SessionStart: string;
}

interface Prediction {
    PredictedDepletion: string;
    DaysRemaining: number;
    RecommendedTopUp: string;
}

export default function SubscribersPage() {
    const [subscribers, setSubscribers] = useState<Subscriber[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');

    // Selection for Details
    const [selectedSub, setSelectedSub] = useState<string | null>(null);
    const [sessions, setSessions] = useState<Session[]>([]);
    const [prediction, setPrediction] = useState<Prediction | null>(null);

    // Modal State
    const [showactionModal, setShowActionModal] = useState(false);
    const [modalMode, setModalMode] = useState<'topup' | 'debit'>('topup');
    const [actionSub, setActionSub] = useState<Subscriber | null>(null);
    const [amount, setAmount] = useState('');
    const [reason, setReason] = useState('');
    const [operationLoading, setOperationLoading] = useState(false);

    const fetchSubscribers = async () => {
        try {
            const res = await fetch(`${OCS_API_URL}/api/v1/ocs/subscribers`);
            if (!res.ok) throw new Error(`HTTP ${res.status}`);
            const data = await res.json();
            setSubscribers(data.subscribers || []);
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Unknown error');
        } finally {
            setLoading(false);
        }
    };

    const fetchDetails = async (subId: string) => {
        setSelectedSub(subId);
        try {
            // Fetch Sessions
            const sessRes = await fetch(`${OCS_API_URL}/api/v1/ocs/usage/${subId}`);
            if (sessRes.ok) {
                const sessData = await sessRes.json();
                setSessions(sessData.sessions || []);
            }

            // Fetch Prediction
            const predRes = await fetch(`${OCS_API_URL}/api/v1/ocs/predict/depletion/${subId}`);
            if (predRes.ok) {
                const predData = await predRes.json();
                setPrediction(predData);
            }
        } catch (e) {
            console.error(e);
        }
    };

    useEffect(() => {
        fetchSubscribers();
    }, []);

    const handleAction = (sub: Subscriber, mode: 'topup' | 'debit') => {
        setActionSub(sub);
        setModalMode(mode);
        setAmount('');
        setReason('');
        setShowActionModal(true);
    };

    const submitAction = async () => {
        if (!actionSub || !amount) return;
        setOperationLoading(true);

        const endpoint = modalMode === 'topup'
            ? `${OCS_API_URL}/api/v1/ocs/balance/topup`
            : `${OCS_API_URL}/api/v1/ocs/admin/charge`;

        const payload = modalMode === 'topup'
            ? { subscriber_id: actionSub.subscriber_id, amount: parseFloat(amount), currency: 'USD' }
            : { subscriber_id: actionSub.subscriber_id, amount: parseFloat(amount), reason };

        try {
            const res = await fetch(endpoint, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(payload)
            });
            if (!res.ok) {
                const errData = await res.json();
                throw new Error(errData.error || 'Operation failed');
            }
            alert(`${modalMode} successful!`);
            setShowActionModal(false);
            fetchSubscribers();
        } catch (err) {
            alert(`Error: ${err instanceof Error ? err.message : 'Failed'}`);
        } finally {
            setOperationLoading(false);
        }
    };

    return (
        <div style={{ display: 'flex', gap: '20px' }}>
            <div style={{ flex: 2 }}>
                <h1>Subscribers</h1>
                {loading && <p>Loading...</p>}
                {!loading && (
                    <div className="card">
                        <table className="table" style={{ width: '100%', textAlign: 'left' }}>
                            <thead>
                                <tr>
                                    <th>ID</th>
                                    <th>Balance</th>
                                    <th>Status</th>
                                    <th>Actions</th>
                                </tr>
                            </thead>
                            <tbody>
                                {subscribers.map(sub => (
                                    <tr
                                        key={sub.subscriber_id}
                                        onClick={() => fetchDetails(sub.subscriber_id)}
                                        style={{
                                            borderBottom: '1px solid #eee',
                                            cursor: 'pointer',
                                            backgroundColor: selectedSub === sub.subscriber_id ? '#e3f2fd' : 'transparent'
                                        }}
                                    >
                                        <td style={{ padding: '10px' }}>{sub.subscriber_id}</td>
                                        <td>{sub.main_balance} {sub.currency}</td>
                                        <td>{sub.status}</td>
                                        <td>
                                            <button onClick={(e) => { e.stopPropagation(); handleAction(sub, 'topup'); }}>Top Up</button>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            {selectedSub && (
                <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: '20px' }}>
                    <h2>Subscriber Details</h2>

                    {/* Prediction Card */}
                    <div className="card" style={{ background: 'linear-gradient(135deg, #1e88e5 0%, #1565c0 100%)', color: 'white' }}>
                        <h3>AI Balance Prediction</h3>
                        {prediction ? (
                            <div>
                                <div style={{ fontSize: '24px', fontWeight: 'bold' }}>{prediction.DaysRemaining} Days</div>
                                <p>Remaining until depletion</p>
                                <p style={{ opacity: 0.8, fontSize: '0.9em' }}>Est. Date: {new Date(prediction.PredictedDepletion).toLocaleDateString()}</p>
                                <div style={{ marginTop: '10px', padding: '8px', backgroundColor: 'rgba(255,255,255,0.2)', borderRadius: '4px' }}>
                                    Recommendation: Top up {prediction.RecommendedTopUp}
                                </div>
                            </div>
                        ) : <p>Loading prediction...</p>}
                    </div>

                    {/* Active Sessions */}
                    <div className="card">
                        <h3>Active Sessions</h3>
                        {sessions.length === 0 ? <p>No active sessions.</p> : (
                            <ul style={{ listStyle: 'none', padding: 0 }}>
                                {sessions.map(s => (
                                    <li key={s.SessionID} style={{ borderBottom: '1px solid #eee', padding: '10px 0' }}>
                                        <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                                            <strong>{s.ServiceType.toUpperCase()}</strong>
                                            <span style={{ color: '#2e7d32' }}>Active</span>
                                        </div>
                                        <div style={{ fontSize: '0.9em', color: '#666' }}>
                                            Used: {s.QuotaUsed} | Charged: {s.AmountCharged}
                                        </div>
                                        <div style={{ fontSize: '0.8em', color: '#999' }}>
                                            Started: {new Date(s.SessionStart).toLocaleTimeString()}
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                </div>
            )}

            {showactionModal && (
                <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                    <div style={{ backgroundColor: 'white', padding: '20px', borderRadius: '8px', width: '300px' }}>
                        <h3>Top Up Balance</h3>
                        <input type="number" value={amount} onChange={e => setAmount(e.target.value)} placeholder="0.00" autoFocus />
                        <div style={{ marginTop: '20px', display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
                            <button onClick={() => setShowActionModal(false)}>Cancel</button>
                            <button onClick={submitAction} disabled={!amount || operationLoading}>Confirm</button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
