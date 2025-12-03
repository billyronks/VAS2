import React from 'react';

const MetricsPage: React.FC = () => {
    return (
        <div>
            <h2>Platform Metrics</h2>
            <p>Here you can display key performance indicators such as request rates, error rates, and latency.</p>
            <ul>
                <li>Requests per second: <strong>—</strong></li>
                <li>Average latency: <strong>—</strong></li>
                <li>Error rate: <strong>—</strong></li>
            </ul>
            <p>Future work: integrate Prometheus / Grafana or expose a /metrics endpoint.</p>
        </div>
    );
};

export default MetricsPage;
