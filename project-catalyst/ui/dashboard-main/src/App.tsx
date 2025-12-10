import { Link, Route, Routes } from 'react-router-dom';
import DashboardPage from './pages/Dashboard';
import TenantsPage from './pages/Tenants';
import SecurityPage from './pages/Security';
import FirewallRules from './pages/FirewallRules';
import RoutesPage from './pages/Routes';
import MetricsPage from './pages/Metrics';
import TokensPage from './pages/Tokens';
import TrafficLogs from './pages/TrafficLogs';

import SubscribersPage from './pages/Subscribers';
import CompliancePage from './pages/Compliance';
import MessagingPage from './pages/Messaging';
import PricingPage from './pages/Pricing';
import InteractivePage from './pages/Interactive';

const App = () => {
  return (
    <div className="main-layout">
      <aside className="sidebar">
        <h1>Catalyst Control Center</h1>
        <nav>
          <ul>
            <li><Link to="/">Overview</Link></li>
            <li><Link to="/tenants">Tenants</Link></li>
            <li><Link to="/subscribers">Subscribers</Link></li>
            <li><Link to="/compliance">Compliance</Link></li>
            <li><Link to="/messaging">Messaging</Link></li>
            <li><Link to="/pricing">Pricing</Link></li>
            <li><Link to="/security">Security</Link></li>
            <li><Link to="/firewall">Firewall Rules</Link></li>
            <li><Link to="/logs">Traffic Logs</Link></li>
            <li><Link to="/routes">Routes</Link></li>
            <li><Link to="/metrics">Metrics</Link></li>
            <li><Link to="/tokens">Tokens</Link></li>
            <li><Link to="/interactive">Interactive</Link></li>
          </ul>
        </nav>
      </aside>
      <main className="content">
        <Routes>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/tenants" element={<TenantsPage />} />
          <Route path="/subscribers" element={<SubscribersPage />} />
          <Route path="/compliance" element={<CompliancePage />} />
          <Route path="/messaging" element={<MessagingPage />} />
          <Route path="/pricing" element={<PricingPage />} />
          <Route path="/security" element={<SecurityPage />} />
          <Route path="/firewall" element={<FirewallRules />} />
          <Route path="/logs" element={<TrafficLogs />} />
          <Route path="/routes" element={<RoutesPage />} />
          <Route path="/metrics" element={<MetricsPage />} />
          <Route path="/tokens" element={<TokensPage />} />
          <Route path="/interactive" element={<InteractivePage />} />
        </Routes>
      </main>
    </div>
  );
};

export default App;
