import React, { useState } from 'react';
import { Link, useLocation } from 'react-router-dom';

interface MenuGroup {
    title: string;
    icon: string;
    items: Array<{ path: string; label: string; icon: string }>;
}

export default function Sidebar() {
    const location = useLocation();
    const isActive = (path: string) => location.pathname === path ? 'active' : '';

    // Track which groups are expanded
    const [expandedGroups, setExpandedGroups] = useState<string[]>(['Platform', 'Messaging']);

    const menuGroups: MenuGroup[] = [
        {
            title: 'Platform',
            icon: '🏢',
            items: [
                { path: '/', label: 'Dashboard', icon: '📊' },
                { path: '/tenants', label: 'Tenants', icon: '🏢' },
                { path: '/subscribers', label: 'Subscribers', icon: '👥' },
                { path: '/routes', label: 'Routes', icon: '🔀' },
                { path: '/operators', label: 'Operators', icon: '📡' },
                { path: '/binds', label: 'Binds', icon: '🔌' },
            ]
        },
        {
            title: 'Messaging & SMS',
            icon: '💬',
            items: [
                { path: '/messaging', label: 'Messaging Hub', icon: '💬' },
                { path: '/broadcast', label: 'Broadcast SMS', icon: '📢' },
                { path: '/cdr', label: 'CDR Records', icon: '📋' },
                { path: '/retries', label: 'Retry Queue', icon: '🔄' },
                { path: '/sms-pricing', label: 'SMS Pricing', icon: '💰' },
                { path: '/dnd', label: 'DND Registry', icon: '🚫' },
            ]
        },
        {
            title: 'Services & USSD',
            icon: '📞',
            items: [
                { path: '/services', label: 'Service Registry', icon: '📞' },
                { path: '/interactive', label: 'Interactive Voice', icon: '🎙️' },
            ]
        },
        {
            title: 'Security',
            icon: '🛡️',
            items: [
                { path: '/firewall', label: 'Firewall', icon: '🛡️' },
                { path: '/security', label: 'Incidents', icon: '⚠️' },
                { path: '/compliance', label: 'Compliance', icon: '✅' },
                { path: '/pricing', label: 'Pricing Rules', icon: '💵' },
            ]
        },
        {
            title: 'System',
            icon: '⚙️',
            items: [
                { path: '/logs', label: 'Traffic Logs', icon: '📝' },
                { path: '/metrics', label: 'Metrics', icon: '📈' },
                { path: '/tokens', label: 'Access Tokens', icon: '🔑' },
            ]
        }
    ];

    const toggleGroup = (groupTitle: string) => {
        setExpandedGroups(prev =>
            prev.includes(groupTitle)
                ? prev.filter(g => g !== groupTitle)
                : [...prev, groupTitle]
        );
    };

    return (
        <aside className="sidebar">
            <h1>Catalyst Control</h1>
            <nav>
                <ul className="menu-groups">
                    {menuGroups.map(group => (
                        <li key={group.title} className="menu-group">
                            <button
                                className="group-header"
                                onClick={() => toggleGroup(group.title)}
                            >
                                <span className="group-icon">{group.icon}</span>
                                <span className="group-title">{group.title}</span>
                                <span className={`chevron ${expandedGroups.includes(group.title) ? 'expanded' : ''}`}>
                                    ▼
                                </span>
                            </button>
                            <ul className={`group-items ${expandedGroups.includes(group.title) ? 'expanded' : 'collapsed'}`}>
                                {group.items.map(item => (
                                    <li key={item.path}>
                                        <Link to={item.path} className={isActive(item.path)}>
                                            <span className="item-icon">{item.icon}</span>
                                            <span className="item-label">{item.label}</span>
                                        </Link>
                                    </li>
                                ))}
                            </ul>
                        </li>
                    ))}
                </ul>
            </nav>

            <div className="sidebar-footer">
                <div className="noc-toggle">
                    <label>
                        <input
                            type="checkbox"
                            onChange={(e) => {
                                if (e.target.checked) document.body.classList.add('noc-mode');
                                else document.body.classList.remove('noc-mode');
                            }}
                        />
                        <span>NOC Mode</span>
                    </label>
                </div>
                <div className="user-profile">
                    <div className="avatar">JS</div>
                    <div className="user-info">
                        <div className="user-name">Admin</div>
                        <div className="user-role">System Admin</div>
                    </div>
                </div>
            </div>
        </aside>
    );
}
