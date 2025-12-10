import React from 'react';
import { Link, useLocation } from 'react-router-dom';

export default function Sidebar() {
    const location = useLocation();
    const isActive = (path: string) => location.pathname === path ? 'active' : '';

    return (
        <aside className="sidebar">
            <h1 style={{ fontSize: '1.25rem', marginBottom: '1.5rem' }}>Catalyst Control</h1>
            <nav style={{ flex: 1 }}>
                <ul style={{ gap: '0.1rem' }}>
                    <li><Link to="/" className={isActive('/')} style={{ fontSize: '0.875rem' }}>Overview</Link></li>
                    <li style={{ marginTop: '1rem', paddingLeft: '1rem', fontSize: '0.7rem', fontWeight: 700, textTransform: 'uppercase', color: 'var(--text-muted)', letterSpacing: '0.05em' }}>Core Services</li>
                    <li><Link to="/tenants" className={isActive('/tenants')} style={{ fontSize: '0.875rem' }}>Tenants</Link></li>
                    <li><Link to="/routes" className={isActive('/routes')} style={{ fontSize: '0.875rem' }}>Routes (UMH)</Link></li>
                    <li><Link to="/firewall" className={isActive('/firewall')} style={{ fontSize: '0.875rem' }}>Firewall Rule</Link></li>
                    <li><Link to="/security" className={isActive('/security')} style={{ fontSize: '0.875rem' }}>Security Incidents</Link></li>

                    <li style={{ marginTop: '1rem', paddingLeft: '1rem', fontSize: '0.7rem', fontWeight: 700, textTransform: 'uppercase', color: 'var(--text-muted)', letterSpacing: '0.05em' }}>Business Logic</li>
                    <li><Link to="/subscribers" className={isActive('/subscribers')} style={{ fontSize: '0.875rem' }}>Subscribers</Link></li>
                    <li><Link to="/pricing" className={isActive('/pricing')} style={{ fontSize: '0.875rem' }}>Pricing Rules</Link></li>
                    <li><Link to="/messaging" className={isActive('/messaging')} style={{ fontSize: '0.875rem' }}>Messaging Hub</Link></li>
                    <li><Link to="/interactive" className={isActive('/interactive')} style={{ fontSize: '0.875rem' }}>Interactive (Voice)</Link></li>
                    <li><Link to="/compliance" className={isActive('/compliance')} style={{ fontSize: '0.875rem' }}>Compliance</Link></li>

                    <li style={{ marginTop: '1rem', paddingLeft: '1rem', fontSize: '0.7rem', fontWeight: 700, textTransform: 'uppercase', color: 'var(--text-muted)', letterSpacing: '0.05em' }}>System</li>
                    <li><Link to="/logs" className={isActive('/logs')} style={{ fontSize: '0.875rem' }}>Traffic Logs</Link></li>
                    <li><Link to="/metrics" className={isActive('/metrics')} style={{ fontSize: '0.875rem' }}>Metrics</Link></li>
                    <li><Link to="/tokens" className={isActive('/tokens')} style={{ fontSize: '0.875rem' }}>Access Tokens</Link></li>
                </ul>
            </nav>

            <div style={{ marginTop: 'auto', borderTop: 'var(--glass-border)', paddingTop: '1rem' }}>
                {/* NOC Toggle */}
                <div style={{ padding: '0 0.5rem 1rem 0.5rem' }}>
                    <label style={{ display: 'flex', alignItems: 'center', cursor: 'pointer', fontSize: '0.75rem', color: 'var(--text-muted)' }}>
                        <input
                            type="checkbox"
                            style={{ width: 'auto', marginRight: '0.5rem' }}
                            onChange={(e) => {
                                if (e.target.checked) document.body.classList.add('noc-mode');
                                else document.body.classList.remove('noc-mode');
                            }}
                        />
                        NOC Mode
                    </label>
                </div>

                <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', padding: '0.5rem', borderRadius: 'var(--radius-md)', background: 'rgba(255,255,255,0.03)' }}>
                    <div style={{ width: '32px', height: '32px', borderRadius: '50%', background: 'linear-gradient(135deg, #3b82f6, #8b5cf6)', display: 'flex', alignItems: 'center', justifyContent: 'center', fontWeight: 'bold' }}>
                        JS
                    </div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                        <div style={{ fontSize: '0.875rem', fontWeight: 600 }}>John Smith</div>
                        <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)', textOverflow: 'ellipsis', overflow: 'hidden' }}>Admin</div>
                    </div>
                    <button style={{ padding: '0.25rem', background: 'transparent', color: 'var(--text-muted)', cursor: 'pointer' }} title="Logout">
                        <svg width="16" height="16" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" /></svg>
                    </button>
                </div>
                <div style={{ display: 'flex', gap: '0.5rem', marginTop: '0.5rem' }}>
                    <Link to="/settings" style={{ fontSize: '0.75rem', color: 'var(--text-muted)', padding: '0.25rem 0.5rem' }}>Settings</Link>
                    <Link to="/help" style={{ fontSize: '0.75rem', color: 'var(--text-muted)', padding: '0.25rem 0.5rem' }}>Help</Link>
                </div>
            </div>
        </aside>
    );
}
