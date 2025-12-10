import React from 'react';
import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer } from 'recharts';

const data = [
    { name: '00:00', sms: 4000, voice: 2400 },
    { name: '04:00', sms: 3000, voice: 1398 },
    { name: '08:00', sms: 2000, voice: 9800 },
    { name: '12:00', sms: 2780, voice: 3908 },
    { name: '16:00', sms: 1890, voice: 4800 },
    { name: '20:00', sms: 2390, voice: 3800 },
    { name: '24:00', sms: 3490, voice: 4300 },
];

const OverviewChart = () => {
    return (
        <div className="card" style={{ height: '300px', marginBottom: '2rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '1rem' }}>
                <h3>Traffic Overview</h3>
                <select style={{ width: 'auto', padding: '0.25rem 0.5rem', fontSize: '0.875rem' }}>
                    <option>Last 24 Hours</option>
                    <option>Last 7 Days</option>
                </select>
            </div>
            <ResponsiveContainer width="100%" height="100%">
                <AreaChart data={data} margin={{ top: 10, right: 30, left: 0, bottom: 0 }}>
                    <defs>
                        <linearGradient id="colorSms" x1="0" y1="0" x2="0" y2="1">
                            <stop offset="5%" stopColor="#8884d8" stopOpacity={0.8} />
                            <stop offset="95%" stopColor="#8884d8" stopOpacity={0} />
                        </linearGradient>
                        <linearGradient id="colorVoice" x1="0" y1="0" x2="0" y2="1">
                            <stop offset="5%" stopColor="#82ca9d" stopOpacity={0.8} />
                            <stop offset="95%" stopColor="#82ca9d" stopOpacity={0} />
                        </linearGradient>
                    </defs>
                    <XAxis dataKey="name" stroke="#64748b" fontSize={12} tickLine={false} axisLine={false} />
                    <YAxis stroke="#64748b" fontSize={12} tickLine={false} axisLine={false} />
                    <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.05)" vertical={false} />
                    <Tooltip
                        contentStyle={{ backgroundColor: '#1e293b', border: '1px solid rgba(255,255,255,0.1)', borderRadius: '8px' }}
                        itemStyle={{ color: '#f8fafc' }}
                    />
                    <Area type="monotone" dataKey="sms" stroke="#8884d8" fillOpacity={1} fill="url(#colorSms)" />
                    <Area type="monotone" dataKey="voice" stroke="#82ca9d" fillOpacity={1} fill="url(#colorVoice)" />
                </AreaChart>
            </ResponsiveContainer>
        </div>
    );
};

export default OverviewChart;
