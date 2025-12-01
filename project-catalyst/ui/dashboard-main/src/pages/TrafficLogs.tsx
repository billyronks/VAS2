import React from 'react';

const TrafficLogs = () => {
    const logs = [
        { id: 'MSG-001', time: '2023-10-27 10:00:01', source: '+1234567890', dest: '+0987654321', action: 'allow', rule: 'Default' },
        { id: 'MSG-002', time: '2023-10-27 10:00:05', source: '+1112223333', dest: '+0987654321', action: 'block', rule: 'R-101' }
    ];

    return (
        <div>
            <h2>Traffic Logs</h2>
            <div className="filters">
                <input type="text" placeholder="Search logs..." />
                <select>
                    <option value="all">All Actions</option>
                    <option value="allow">Allow</option>
                    <option value="block">Block</option>
                </select>
            </div>
            <table className="table">
                <thead>
                    <tr>
                        <th>Time</th>
                        <th>Message ID</th>
                        <th>Source</th>
                        <th>Destination</th>
                        <th>Action</th>
                        <th>Rule ID</th>
                    </tr>
                </thead>
                <tbody>
                    {logs.map(log => (
                        <tr key={log.id}>
                            <td>{log.time}</td>
                            <td>{log.id}</td>
                            <td>{log.source}</td>
                            <td>{log.dest}</td>
                            <td><span className={`badge ${log.action}`}>{log.action}</span></td>
                            <td>{log.rule}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
};

export default TrafficLogs;
