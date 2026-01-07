import React, { useState, useEffect } from 'react';

export default function DND() {
    const [numbers, setNumbers] = useState<string[]>([]);
    const [loading, setLoading] = useState(true);
    const [newNumber, setNewNumber] = useState('');
    const [searchTerm, setSearchTerm] = useState('');

    useEffect(() => {
        fetchNumbers();
    }, []);

    const fetchNumbers = async () => {
        try {
            const res = await fetch('/api/v1/dnd/list', { credentials: 'include' });
            if (res.ok) {
                const data = await res.json();
                setNumbers(data.numbers || []);
            }
        } catch (err) {
            console.error(err);
        } finally {
            setLoading(false);
        }
    };

    const handleAdd = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!newNumber.trim()) return;

        try {
            const res = await fetch('/api/v1/dnd/add', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                credentials: 'include',
                body: JSON.stringify({ msisdn: newNumber.trim() })
            });
            if (res.ok) {
                setNewNumber('');
                fetchNumbers();
            }
        } catch (err) {
            console.error(err);
        }
    };

    const handleRemove = async (msisdn: string) => {
        try {
            const res = await fetch('/api/v1/dnd/remove', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                credentials: 'include',
                body: JSON.stringify({ msisdn })
            });
            if (res.ok) {
                fetchNumbers();
            }
        } catch (err) {
            console.error(err);
        }
    };

    const filteredNumbers = numbers.filter(n => n.includes(searchTerm));

    return (
        <div className="page-container">
            <header className="page-header">
                <div>
                    <h1 className="page-title">DND Registry</h1>
                    <p className="page-subtitle">Manage Do-Not-Disturb numbers for promotional SMS blocking</p>
                </div>
            </header>

            <div className="card" style={{ marginBottom: '1.5rem' }}>
                <h2>Add Number to DND</h2>
                <form onSubmit={handleAdd} style={{ display: 'flex', gap: '1rem' }}>
                    <input
                        type="text"
                        className="form-input"
                        placeholder="e.g. 2348012345678"
                        value={newNumber}
                        onChange={e => setNewNumber(e.target.value)}
                        style={{ flex: 1 }}
                    />
                    <button type="submit" className="btn btn-primary">Add to DND</button>
                </form>
            </div>

            <div className="card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem' }}>
                    <h2>DND Numbers ({filteredNumbers.length})</h2>
                    <input
                        type="text"
                        className="form-input"
                        placeholder="Search numbers..."
                        value={searchTerm}
                        onChange={e => setSearchTerm(e.target.value)}
                        style={{ width: '250px' }}
                    />
                </div>

                {loading ? (
                    <div style={{ padding: '2rem', textAlign: 'center' }}>Loading...</div>
                ) : (
                    <table className="data-table">
                        <thead>
                            <tr>
                                <th>Phone Number</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {filteredNumbers.length === 0 ? (
                                <tr>
                                    <td colSpan={2} style={{ textAlign: 'center', padding: '2rem' }}>
                                        No numbers in DND registry
                                    </td>
                                </tr>
                            ) : (
                                filteredNumbers.map(num => (
                                    <tr key={num}>
                                        <td style={{ fontFamily: 'monospace' }}>{num}</td>
                                        <td>
                                            <button
                                                onClick={() => handleRemove(num)}
                                                className="btn btn-secondary"
                                                style={{ fontSize: '0.85rem' }}
                                            >
                                                Remove
                                            </button>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                )}
            </div>
        </div>
    );
}
