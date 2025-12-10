import React, { useEffect, useState } from 'react';
import {
    SDP_API_URL,
    UMH_API_URL,
    FIREWALL_API_URL,
    COMPLIANCE_API_URL,
    MESSAGING_API_URL,
    OCS_API_URL
} from '../config';

interface ServiceStatus {
    name: string;
    url: string;
    status: 'up' | 'down' | 'checking';
}

const services = [
    { name: 'SDP Core', url: SDP_API_URL },
    { name: 'UMH Core', url: UMH_API_URL },
    { name: 'Firewall', url: FIREWALL_API_URL },
    { name: 'Compliance', url: COMPLIANCE_API_URL },
    { name: 'Messaging', url: MESSAGING_API_URL },
    { name: 'OCS', url: OCS_API_URL },
];

const ServiceHealthWidget = () => {
    const [statuses, setStatuses] = useState<ServiceStatus[]>(
        services.map(s => ({ ...s, status: 'checking' }))
    );

    useEffect(() => {
        const checkHealth = async () => {
            const results = await Promise.all(
                services.map(async (service) => {
                    try {
                        const controller = new AbortController();
                        const timeoutId = setTimeout(() => controller.abort(), 2000); // 2s timeout
                        const res = await fetch(`${service.url}/healthz`, {
                            signal: controller.signal,
                            method: 'GET'
                        });
                        clearTimeout(timeoutId);
                        return { ...service, status: res.ok ? 'up' : 'down' } as ServiceStatus;
                    } catch (e) {
                        return { ...service, status: 'down' } as ServiceStatus;
                    }
                })
            );
            setStatuses(results);
        };

        checkHealth();
        const interval = setInterval(checkHealth, 30000); // Poll every 30s
        return () => clearInterval(interval);
    }, []);

    return (
        <div className="card" style={{ marginBottom: '20px' }}>
            <h3>Service Health</h3>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: '1rem' }}>
                {statuses.map((s) => {
                    let statusClass = 'status-warning';
                    let statusText = 'Checking...';
                    if (s.status === 'up') { statusClass = 'status-success'; statusText = 'Operational'; }
                    if (s.status === 'down') { statusClass = 'status-error'; statusText = 'Outage'; }

                    return (
                        <div key={s.name} style={{
                            display: 'flex',
                            alignItems: 'center',
                            gap: '12px',
                            padding: '12px',
                            background: 'rgba(0, 0, 0, 0.3)', // Dark background for contrast
                            borderRadius: 'var(--radius-md)',
                            border: 'var(--glass-border)'
                        }}>
                            <div className={`status-pill ${statusClass}`} style={{ width: '10px', height: '10px', padding: 0, borderRadius: '50%' }} />
                            <div>
                                <div style={{ fontWeight: 600, fontSize: '0.95rem' }}>{s.name}</div>
                                <div style={{ fontSize: '0.8rem', color: 'var(--text-muted)' }}>{statusText}</div>
                            </div>
                        </div>
                    );
                })}
            </div>
        </div>
    );
};

export default ServiceHealthWidget;
