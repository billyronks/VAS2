import React, { useEffect, useState } from 'react';
import { MESSAGING_API_URL } from '../config';
import './Tokens.css'; // Reusing styles

interface Message {
    id: string;
    to: string;
    text: string;
    status: string;
    timestamp: string;
}

export default function MessagingPage() {
    const [messages, setMessages] = useState<Message[]>([]);
    const [loading, setLoading] = useState(false);

    // Send Message Modal
    const [showModal, setShowModal] = useState(false);
    const [newMessage, setNewMessage] = useState({ to: '', text: '' });

    const fetchMessages = async () => {
        setLoading(true);
        const token = sessionStorage.getItem('sdp_token');
        try {
            const res = await fetch(`${MESSAGING_API_URL}/api/v1/messages`, {
                headers: { 'Authorization': `Bearer ${token}` }
            });
            if (!res.ok) throw new Error('Failed to fetch messages');
            const data = await res.json();
            setMessages(data.messages || []);
        } catch (e) {
            console.error(e);
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        fetchMessages();
        const interval = setInterval(fetchMessages, 5000); // Poll for new messages
        return () => clearInterval(interval);
    }, []);

    const handleSendMessage = async () => {
        setLoading(true);
        const token = sessionStorage.getItem('sdp_token');
        try {
            const res = await fetch(`${MESSAGING_API_URL}/api/v1/messages`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${token}`
                },
                body: JSON.stringify(newMessage)
            });
            if (!res.ok) throw new Error('Failed to send message');
            setShowModal(false);
            fetchMessages();
            setNewMessage({ to: '', text: '' });
        } catch (e) {
            alert('Error sending message');
        } finally {
            setLoading(false);
        }
    };

    return (
        <div>
            <h1>Messaging Hub</h1>
            <div className="card">
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '15px' }}>
                    <h2>Message History</h2>
                    <button onClick={() => setShowModal(true)} style={{ backgroundColor: '#4caf50', color: 'white', padding: '8px 16px', border: 'none', borderRadius: '4px', cursor: 'pointer' }}>
                        + Send Message
                    </button>
                </div>
                {loading && messages.length === 0 ? <p>Loading...</p> : (
                    <table className="table" style={{ width: '100%', textAlign: 'left' }}>
                        <thead>
                            <tr>
                                <th>Time</th>
                                <th>To</th>
                                <th>Message</th>
                                <th>Status</th>
                            </tr>
                        </thead>
                        <tbody>
                            {messages.map((m, i) => (
                                <tr key={i} style={{ borderBottom: '1px solid #eee' }}>
                                    <td style={{ padding: '10px' }}>{new Date(m.timestamp).toLocaleString()}</td>
                                    <td>{m.to}</td>
                                    <td>{m.text}</td>
                                    <td>
                                        <span style={{
                                            padding: '4px 8px',
                                            borderRadius: '4px',
                                            backgroundColor: m.status === 'sent' ? '#e8f5e9' : '#ffebee',
                                            color: m.status === 'sent' ? '#2e7d32' : '#c62828'
                                        }}>
                                            {m.status}
                                        </span>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                )}
            </div>

            {showModal && (
                <div style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, backgroundColor: 'rgba(0,0,0,0.5)', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
                    <div style={{ backgroundColor: 'white', padding: '20px', borderRadius: '8px', width: '400px' }}>
                        <h3>Send New Message</h3>
                        <div className="form-group">
                            <label>To (Phone Number)</label>
                            <input value={newMessage.to} onChange={e => setNewMessage({ ...newMessage, to: e.target.value })} autoFocus placeholder="e.g. 15550001234" />
                        </div>
                        <div className="form-group">
                            <label>Message</label>
                            <textarea
                                value={newMessage.text}
                                onChange={e => setNewMessage({ ...newMessage, text: e.target.value })}
                                style={{ width: '100%', minHeight: '80px', padding: '8px', borderRadius: '4px', border: '1px solid #ddd' }}
                            />
                        </div>
                        <div style={{ marginTop: '20px', display: 'flex', justifyContent: 'flex-end', gap: '10px' }}>
                            <button onClick={() => setShowModal(false)}>Cancel</button>
                            <button onClick={handleSendMessage} style={{ backgroundColor: '#2196f3', color: 'white' }}>Send</button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
