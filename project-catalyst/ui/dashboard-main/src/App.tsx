import { Link, Route, Routes } from 'react-router-dom';
import Sidebar from './components/Sidebar';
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
import InteractivePage from './pages/Interactive';
import ServicesPage from './pages/Services';
import BindManagementPage from './pages/BindManagement';
import OperatorsPage from './pages/Operators';
import PricingPage from './pages/Pricing';
import DNDPage from './pages/DND';

// PAiCore SMSC Pages
import BroadcastPage from './pages/Broadcast';
import CDRPage from './pages/CDR';
import RetryQueuePage from './pages/RetryQueue';

const App = () => {
  return (
    <div className="main-layout">
      <Sidebar />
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
          <Route path="/services" element={<ServicesPage />} />
          <Route path="/binds" element={<BindManagementPage />} />
          <Route path="/operators" element={<OperatorsPage />} />
          <Route path="/sms-pricing" element={<PricingPage />} />
          <Route path="/dnd" element={<DNDPage />} />

          {/* PAiCore SMSC Routes */}
          <Route path="/broadcast" element={<BroadcastPage />} />
          <Route path="/cdr" element={<CDRPage />} />
          <Route path="/retries" element={<RetryQueuePage />} />
        </Routes>
      </main>
    </div>
  );
};

export default App;
