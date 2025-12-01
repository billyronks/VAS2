import React, { useState } from 'react';

const FirewallRules = () => {
  const [rules, setRules] = useState([
    { id: 'R-101', priority: 1, action: 'block', source: 'Global', description: 'Block known spam sources' },
    { id: 'R-102', priority: 10, action: 'allow', source: 'Partner-A', description: 'Allow trusted partner traffic' }
  ]);

  return (
    <div>
      <h2>Firewall Rules</h2>
      <div className="actions">
        <button className="btn-primary">Add Rule</button>
      </div>
      <table className="table">
        <thead>
          <tr>
            <th>Priority</th>
            <th>ID</th>
            <th>Action</th>
            <th>Source</th>
            <th>Description</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          {rules.map(rule => (
            <tr key={rule.id}>
              <td>{rule.priority}</td>
              <td>{rule.id}</td>
              <td><span className={`badge ${rule.action}`}>{rule.action}</span></td>
              <td>{rule.source}</td>
              <td>{rule.description}</td>
              <td>
                <button>Edit</button>
                <button>Delete</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

export default FirewallRules;
