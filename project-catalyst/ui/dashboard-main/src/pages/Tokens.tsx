import React, { useState } from 'react';
import './Tokens.css';
import { SDP_API_URL } from '../config';

export default function TokensPage() {
    const [tenantId, setTenantId] = useState('');
    const [scopes, setScopes] = useState('admin');
    const [token, setToken] = useState('');
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [copied, setCopied] = useState(false);

    const generateToken = async () => {
        setLoading(true);
        setError('');
        setToken('');
        setCopied(false);

        try {
            const response = await fetch(`${SDP_API_URL}/api/v1/tokens`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                credentials: 'include', // Send/receive cookies
                body: JSON.stringify({
                    tenantId: tenantId || undefined,
                    scopes: scopes.split(',').map(s => s.trim()).filter(s => s),
                }),
            });

            if (!response.ok) {
                throw new Error(`Failed to generate token: ${response.statusText}`);
            }

            const data = await response.json();
            // Cookie is set automatically by browser (HTTP-only, secure)
            setToken('✓ Authenticated - Cookie set securely');
        } catch (err) {
            setError(err instanceof Error ? err.message : 'An unknown error occurred');
        } finally {
            setLoading(false);
        }
    };

    const copyToClipboard = () => {
        navigator.clipboard.writeText(token);
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };

    return (
        <div>
            <h1>Token Management</h1>
            <p className="subtitle">Generate JWT tokens for API authentication</p>

            <div className="card">
                <h2>Generate New Token</h2>

                <div className="form-group">
                    <label htmlFor="tenantId">Tenant ID (optional)</label>
                    <input
                        id="tenantId"
                        type="text"
                        value={tenantId}
                        onChange={(e) => setTenantId(e.target.value)}
                        placeholder="Leave empty for default-tenant"
                    />
                    <small>The tenant identifier for this token. Defaults to 'default-tenant' if not provided.</small>
                </div>

                <div className="form-group">
                    <label htmlFor="scopes">Scopes (comma-separated)</label>
                    <input
                        id="scopes"
                        type="text"
                        value={scopes}
                        onChange={(e) => setScopes(e.target.value)}
                        placeholder="admin"
                    />
                    <small>Comma-separated list of scopes (e.g., 'admin', 'read', 'write'). Defaults to 'admin'.</small>
                </div>

                <button onClick={generateToken} disabled={loading}>
                    {loading ? 'Generating...' : 'Generate Token'}
                </button>

                {error && (
                    <div className="error-message">
                        <strong>Error:</strong> {error}
                    </div>
                )}

                {token && (
                    <div className="token-result">
                        <h3>✓ Authentication Successful</h3>
                        <div className="token-display" style={{ background: 'rgba(16, 185, 129, 0.1)', border: '1px solid rgba(16, 185, 129, 0.3)', padding: '1rem', borderRadius: '8px' }}>
                            <p style={{ color: '#10b981', margin: 0, fontSize: '1.1rem', fontWeight: 600 }}>🔒 Secure cookie has been set</p>
                        </div>
                        <div className="token-info">
                            <p><strong>Valid for:</strong> 24 hours</p>
                            <p><strong>Security:</strong> Token stored in HTTP-only cookie (protected from JavaScript access)</p>
                            <p><strong>Usage:</strong> All authenticated API requests will automatically include the cookie</p>
                        </div>
                    </div>
                )}
            </div>

            <div className="card info-card">
                <h2>When to Generate Tokens</h2>
                <p>Tokens are used for authenticating API requests. Generate a new token when:</p>
                <ul>
                    <li><strong>Testing APIs:</strong> Use tokens in Postman or other API clients</li>
                    <li><strong>Different Tenants:</strong> Create tokens for specific tenant contexts</li>
                    <li><strong>Different Scopes:</strong> Generate tokens with specific permissions (admin, read-only, etc.)</li>
                    <li><strong>Integration:</strong> Provide tokens to external services that need API access</li>
                    <li><strong>Token Expiry:</strong> Regenerate when tokens expire (24 hours by default)</li>
                </ul>
                <p className="note">
                    <strong>Note:</strong> Tokens are NOT tied to adding carriers, customers, or other business entities.
                    They are purely for authentication and authorization.
                </p>
            </div>
        </div>
    );
}
// Note: getAuthHeaders() has been removed - authentication now uses HTTP-only cookies
// Use credentials: 'include' in fetch calls instead
