import React, { useEffect, useState } from 'react';
import StatCard from '../components/StatCard';
import TrafficTable from '../components/TrafficTable';
import ServiceHealthWidget from '../components/ServiceHealthWidget';
import LiveTrafficChart from '../components/LiveTrafficChart';
// import OverviewChart from '../components/OverviewChart'; // Replaced by Live Chart
import { SDP_API_URL, UMH_API_URL, FIREWALL_API_URL } from '../config';

const initialStats = [
  { title: 'Active Tenants', value: '-', helper: 'loading...' },
  { title: 'Messaging TPS', value: '102,340', helper: 'p99 latency 38 ms' },
  { title: 'Voice CPS', value: '27,400', helper: 'geo-active in 5 regions' },
  { title: 'Security Alerts', value: '3', helper: 'all mitigated' }
];

const DashboardPage = () => {
  const [stats, setStats] = useState(initialStats);

  useEffect(() => {
    // Fetch Tenants Count
    fetch(`${SDP_API_URL}/api/v1/tenants`)
      .then(async (res) => {
        if (!res.ok) return;
        const text = await res.text();
        const data = text ? JSON.parse(text) : {};
        const count = data.tenants ? data.tenants.length : 0;

        setStats(prev => prev.map(stat =>
          stat.title === 'Active Tenants'
            ? { ...stat, value: count.toString(), helper: '↑ 8% MoM' }
            : stat
        ));
      })
      .catch(e => console.error('Failed to fetch tenants for stats:', e));

    // Fetch UMH Stats (Messaging/Voice)
    fetch(`${UMH_API_URL}/api/v1/stats`)
      .then(async (res) => {
        if (!res.ok) return;
        const text = await res.text();
        const data = text ? JSON.parse(text) : {};

        setStats(prev => prev.map(stat => {
          if (stat.title === 'Messaging TPS' && data.messaging_tps !== undefined) {
            return { ...stat, value: data.messaging_tps.toLocaleString() };
          }
          if (stat.title === 'Voice CPS' && data.voice_cps !== undefined) {
            return { ...stat, value: data.voice_cps.toLocaleString() };
          }
          return stat;
        }));
      })
      .catch(e => console.error('Failed to fetch UMH stats:', e));

    // Fetch Firewall Stats
    fetch(`${FIREWALL_API_URL}/api/v1/stats`)
      .then(async (res) => {
        if (!res.ok) return;
        const text = await res.text();
        const data = text ? JSON.parse(text) : {};

        setStats(prev => prev.map(stat => {
          if (stat.title === 'Security Alerts' && data.active_alerts !== undefined) {
            return { ...stat, value: data.active_alerts.toString() };
          }
          return stat;
        }));
      })
      .catch(e => console.error('Failed to fetch Firewall stats:', e));
  }, []);

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '2rem' }}>
        <div>
          <h2 style={{ marginBottom: '0.5rem' }}>Platform Health</h2>
          <p style={{ margin: 0, color: 'var(--text-muted)' }}>Unified observability across messaging, voice, and compliance workloads.</p>
        </div>
        <div style={{ display: 'flex', gap: '1rem' }}>
          <button className="secondary">Export Report</button>
          <button>Add Widget</button>
        </div>
      </div>

      <ServiceHealthWidget />

      <div className="cards">
        {stats.map(stat => (
          <StatCard key={stat.title} {...stat} />
        ))}
      </div>

      <LiveTrafficChart />



      <h3 className="section-title">Real-time Traffic</h3>
      <TrafficTable />
    </div>
  );
};

export default DashboardPage;
