import { Link, Route, Routes } from 'react-router-dom';
import DashboardPage from './pages/Dashboard';
import TenantsPage from './pages/Tenants';
import SecurityPage from './pages/Security';

const App = () => {
  return (
    <div className="main-layout">
      <aside className="sidebar">
        <h1>Catalyst Control Center</h1>
        <nav>
          <ul>
            <li><Link to="/">Overview</Link></li>
            <li><Link to="/tenants">Tenants</Link></li>
            <li><Link to="/security">Security</Link></li>
          </ul>
        </nav>
      </aside>
      <main className="content">
        <Routes>
          <Route path="/" element={<DashboardPage />} />
          <Route path="/tenants" element={<TenantsPage />} />
          <Route path="/security" element={<SecurityPage />} />
        </Routes>
      </main>
    </div>
  );
};

export default App;
