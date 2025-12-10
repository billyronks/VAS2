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
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(150px, 1fr))', gap: '15px' }}>
                {statuses.map((s) => (
                    <div key={s.name} style={{
                        display: 'flex',
                        alignItems: 'center',
                        gap: '10px',
                        padding: '10px',
                        backgroundColor: '#f8f9fa',
                        borderRadius: '6px'
                    }}>
                        <div style={{
                            width: '12px',
                            height: '12px',
                            borderRadius: '50%',
                            backgroundColor: s.status === 'up' ? '#4caf50' : s.status === 'down' ? '#f44336' : '#ff9800'
                        }} />
                        <div>
                            <div style={{ fontWeight: 500 }}>{s.name}</div>
                            <div style={{ fontSize: '0.8em', color: '#666' }}>
                                {s.status === 'up' ? 'Operational' : s.status === 'down' ? 'Outage' : 'Checking...'}
                            </div>
                        </div>
                    </div>
                ))}
            </div>
        </div>
    );
};

export default ServiceHealthWidget;
