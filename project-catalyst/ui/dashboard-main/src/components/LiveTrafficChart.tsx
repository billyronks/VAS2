import React, { useEffect, useState, useRef } from 'react';
import {
    LineChart,
    Line,
    XAxis,
    YAxis,
    CartesianGrid,
    Tooltip,
    ResponsiveContainer,
    Area,
    AreaChart
} from 'recharts';
import { INTERACTIVE_API_URL } from '../config';

interface TrafficPoint {
    time: string; // HH:mm:ss
    timestamp: number;
    tps: number;
    active_sessions: number;
    flows_count: number;
    latency_ms: number;
}

const MAX_POINTS = 60; // 60 seconds history

export default function LiveTrafficChart() {
    const [data, setData] = useState<TrafficPoint[]>([]);
    const [isConnected, setIsConnected] = useState(false);
    const [latency, setLatency] = useState(0);
    const wsRef = useRef<WebSocket | null>(null);

    // Initial fill with empty data for smooth chart start
    useEffect(() => {
        const initialData = Array.from({ length: MAX_POINTS }).map((_, i) => ({
            time: '',
            timestamp: Date.now() - ((MAX_POINTS - i) * 1000),
            tps: 0,
            active_sessions: 0,
            flows_count: 0,
            latency_ms: 0
        }));
        setData(initialData);
    }, []);

    useEffect(() => {
        // Construct WebSocket URL
        // Replace http/https with ws/wss
        const wsUrl = INTERACTIVE_API_URL.replace(/^http/, 'ws') + '/ws/stats';

        const connect = () => {
            console.log('Connecting to WebSocket:', wsUrl);
            const ws = new WebSocket(wsUrl);
            wsRef.current = ws;

            ws.onopen = () => {
                console.log('WebSocket Connected');
                setIsConnected(true);
            };

            ws.onmessage = (event) => {
                try {
                    const stats = JSON.parse(event.data);
                    const now = new Date();
                    const timeString = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`;

                    setLatency(stats.latency_ms);

                    setData(prevData => {
                        const newData = [...prevData, {
                            time: timeString,
                            timestamp: stats.timestamp,
                            tps: stats.tps,
                            active_sessions: stats.active_sessions,
                            flows_count: stats.flows_count,
                            latency_ms: stats.latency_ms
                        }];
                        // Keep only last MAX_POINTS
                        return newData.slice(-MAX_POINTS);
                    });
                } catch (e) {
                    console.error('Error parsing WS message:', e);
                }
            };

            ws.onclose = () => {
                console.log('WebSocket Disconnected');
                setIsConnected(false);
                // Reconnect after 2s
                setTimeout(connect, 2000);
            };

            ws.onerror = (err) => {
                console.error('WebSocket Error:', err);
                ws.close();
            };
        };

        connect();

        return () => {
            if (wsRef.current) {
                wsRef.current.close();
            }
        };
    }, []);

    return (
        <div className="card" style={{ height: '400px', display: 'flex', flexDirection: 'column', position: 'relative' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
                    <h3 style={{ margin: 0 }}>Network Pulse (Live)</h3>
                    <span className={`status-pill ${isConnected ? 'status-success' : 'status-error'}`}
                        style={{ transition: 'all 0.3s' }}>
                        {isConnected ? 'LIVE FEED' : 'OFFLINE'}
                    </span>
                </div>
                <div style={{ display: 'flex', gap: '1rem' }}>
                    <div style={{ textAlign: 'right' }}>
                        <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>TPS</div>
                        <div style={{ fontSize: '1.25rem', fontWeight: 700, color: '#3b82f6' }}>
                            {data[data.length - 1]?.tps || 0}
                        </div>
                    </div>
                    <div style={{ textAlign: 'right' }}>
                        <div style={{ fontSize: '0.75rem', color: 'var(--text-muted)' }}>Latency</div>
                        <div style={{ fontSize: '1.25rem', fontWeight: 700, color: latency > 50 ? '#ef4444' : '#10b981' }}>
                            {latency}ms
                        </div>
                    </div>
                </div>
            </div>

            <div style={{ flex: 1, minHeight: 0 }}>
                <ResponsiveContainer width="100%" height="100%">
                    <AreaChart data={data}>
                        <defs>
                            <linearGradient id="colorTps" x1="0" y1="0" x2="0" y2="1">
                                <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.3} />
                                <stop offset="95%" stopColor="#3b82f6" stopOpacity={0} />
                            </linearGradient>
                            <linearGradient id="colorSessions" x1="0" y1="0" x2="0" y2="1">
                                <stop offset="5%" stopColor="#8b5cf6" stopOpacity={0.3} />
                                <stop offset="95%" stopColor="#8b5cf6" stopOpacity={0} />
                            </linearGradient>
                        </defs>
                        <CartesianGrid strokeDasharray="3 3" stroke="rgba(255,255,255,0.05)" vertical={false} />
                        <XAxis
                            dataKey="time"
                            stroke="var(--text-muted)"
                            fontSize={10}
                            tickLine={false}
                            axisLine={false}
                            interval={5} // Show every 5th second
                        />
                        <YAxis
                            stroke="var(--text-muted)"
                            fontSize={10}
                            tickLine={false}
                            axisLine={false}
                        />
                        <Tooltip
                            contentStyle={{ backgroundColor: 'rgba(15, 23, 42, 0.9)', borderColor: 'rgba(255,255,255,0.1)', borderRadius: '8px' }}
                            itemStyle={{ color: '#fff' }}
                        />
                        <Area
                            type="monotone"
                            dataKey="tps"
                            stroke="#3b82f6"
                            strokeWidth={2}
                            fillOpacity={1}
                            fill="url(#colorTps)"
                            isAnimationActive={false} // Disable animation for smooth realtime
                            name="TPS"
                        />
                        <Area
                            type="monotone"
                            dataKey="active_sessions"
                            stroke="#8b5cf6"
                            strokeWidth={2}
                            fillOpacity={1}
                            fill="url(#colorSessions)"
                            isAnimationActive={false}
                            name="Active Sessions"
                        />
                    </AreaChart>
                </ResponsiveContainer>
            </div>
        </div>
    );
}
