const tenants = [
  { name: 'Orbit Mobile', region: 'EMEA', status: 'Active', sandbox: 'Enabled' },
  { name: 'Velocity Wireless', region: 'APAC', status: 'Active', sandbox: 'Enabled' },
  { name: 'BlueSky Telecom', region: 'LATAM', status: 'Pending', sandbox: 'Disabled' }
];

const TenantsPage = () => (
  <div>
    <h2>Tenant Directory</h2>
    <p>Manage provisioning states, sandbox environments, and SLA adherence.</p>
    <table className="table">
      <thead>
        <tr>
          <th>Name</th>
          <th>Region</th>
          <th>Status</th>
          <th>Sandbox</th>
        </tr>
      </thead>
      <tbody>
        {tenants.map(tenant => (
          <tr key={tenant.name}>
            <td>{tenant.name}</td>
            <td>{tenant.region}</td>
            <td>{tenant.status}</td>
            <td>{tenant.sandbox}</td>
          </tr>
        ))}
      </tbody>
    </table>
  </div>
);

export default TenantsPage;
