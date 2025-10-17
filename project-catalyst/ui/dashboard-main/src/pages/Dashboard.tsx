import StatCard from '../components/StatCard';
import TrafficTable from '../components/TrafficTable';

const stats = [
  { title: 'Active Tenants', value: '214', helper: '↑ 8% MoM' },
  { title: 'Messaging TPS', value: '102,340', helper: 'p99 latency 38 ms' },
  { title: 'Voice CPS', value: '27,400', helper: 'geo-active in 5 regions' },
  { title: 'Security Alerts', value: '3', helper: 'all mitigated' }
];

const DashboardPage = () => {
  return (
    <div>
      <h2>Platform Health</h2>
      <p>Unified observability across messaging, voice, and compliance workloads.</p>
      <div className="cards">
        {stats.map(stat => (
          <StatCard key={stat.title} {...stat} />
        ))}
      </div>

      <h3 className="section-title">Real-time Traffic</h3>
      <TrafficTable />
    </div>
  );
};

export default DashboardPage;
