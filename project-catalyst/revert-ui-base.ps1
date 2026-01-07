$ErrorActionPreference = "Stop"
$User = "solaro"
$HostName = "102.217.214.105"
$JumpHost = "13.43.11.75"
$KeyPath = "$HOME\Documents\BR\id_rsa"
$RemoteDir = "~/project-catalyst"

$ProxyCmd = "ssh -i `"$KeyPath`" -W %h:%p $User@$JumpHost"
$SshOptions = @("-o", "ConnectTimeout=60", "-o", "StrictHostKeyChecking=no", "-o", "ProxyCommand=$ProxyCmd")

Write-Host "Reverting UI files to base state..." -ForegroundColor Cyan

# 1. App.tsx (No new routes)
$AppContent = @"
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
import ProvidersPage from './pages/Providers';
import PricingPage from './pages/Pricing';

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
          <Route path="/providers" element={<ProvidersPage />} />
        </Routes>
      </main>
    </div>
  );
};

export default App;
"@
$AppContent | Set-Content -Path "ui\dashboard-main\src\App.tsx"

# 2. Sidebar.tsx (No new links)
$SidebarContent = @"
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
                    <li><Link to="/services" className={isActive('/services')} style={{ fontSize: '0.875rem' }}>Service Registry</Link></li>
                    <li><Link to="/providers" className={isActive('/providers')} style={{ fontSize: '0.875rem' }}>Provider Config</Link></li>
                    <li><Link to="/compliance" className={isActive('/compliance')} style={{ fontSize: '0.875rem' }}>Compliance</Link></li>

                    <li style={{ marginTop: '1rem', paddingLeft: '1rem', fontSize: '0.7rem', fontWeight: 700, textTransform: 'uppercase', color: 'var(--text-muted)', letterSpacing: '0.05em' }}>System</li>
                    <li><Link to="/logs" className={isActive('/logs')} style={{ fontSize: '0.875rem' }}>Traffic Logs</Link></li>
                    <li><Link to="/metrics" className={isActive('/metrics')} style={{ fontSize: '0.875rem' }}>Metrics</Link></li>
                    <li><Link to="/tokens" className={isActive('/tokens')} style={{ fontSize: '0.875rem' }}>Access Tokens</Link></li>
                </ul>
            </nav>

            <div style={{ marginTop: 'auto', borderTop: 'var(--glass-border)', paddingTop: '1rem' }}>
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
                    <div style={{ width: '32px', height: '32px', borderRadius: '50%', background: 'linear-gradient(135deg, #3b82f6, #8b5cf6)', display: 'flex', alignItems: 'center', justifyContent: 'center', fontWeight: 'bold' }}>JS</div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                        <div style={{ fontSize: '0.875rem', fontWeight: 600 }}>John Smith</div>
                        <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)', textOverflow: 'ellipsis', overflow: 'hidden' }}>Admin</div>
                    </div>
                </div>
                <div style={{ display: 'flex', gap: '0.5rem', marginTop: '0.5rem' }}>
                    <Link to="/settings" style={{ fontSize: '0.75rem', color: 'var(--text-muted)', padding: '0.25rem 0.5rem' }}>Settings</Link>
                    <Link to="/help" style={{ fontSize: '0.75rem', color: 'var(--text-muted)', padding: '0.25rem 0.5rem' }}>Help</Link>
                </div>
            </div>
        </aside>
    );
}
"@
$SidebarContent | Set-Content -Path "ui\dashboard-main\src\components\Sidebar.tsx"

Write-Host "Uploading reverted files..." -ForegroundColor Cyan
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\App.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/"
scp @SshOptions -i "$KeyPath" `
    ui\dashboard-main\src\components\Sidebar.tsx `
    "${User}@${HostName}:${RemoteDir}/ui/dashboard-main/src/components/"

Write-Host "Triggering build..." -ForegroundColor Yellow
$BuildCmd = @"
cd $RemoteDir
docker compose up -d --build --no-deps dashboard-ui
docker ps | grep dashboard-ui
"@
$BuildCmd = $BuildCmd -replace "`r`n", "`n"
ssh @SshOptions -i "$KeyPath" "${User}@${HostName}" $BuildCmd

Write-Host "✅ Revert complete. Checking status..." -ForegroundColor Green
