import React, { useEffect, useState } from 'react';

interface RoutePolicy {
  id: string;
  name: string;
  priority: number;
  criteria: Record<string, any>;
  actions: Record<string, any>;
}

const RoutesPage: React.FC = () => {
  const [routes, setRoutes] = useState<RoutePolicy[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetch('http://localhost:8091/api/v1/routes')
      .then(async (res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`);
        return res.json();
      })
      .then((data) => {
        setRoutes(data);
        setLoading(false);
      })
      .catch((e) => {
        setError(e.message);
        setLoading(false);
      });
  }, []);

  if (loading) return <div>Loading routes…</div>;
  if (error) return <div style={{ color: 'red' }}>Error loading routes: {error}</div>;

  return (
    <div>
      <h2>Routing Policies</h2>
      {routes.length === 0 ? (
        <p>No routes configured.</p>
      ) : (
        <table className="table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Name</th>
              <th>Priority</th>
              <th>Criteria</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {routes.map((r) => (
              <tr key={r.id}>
                <td>{r.id}</td>
                <td>{r.name}</td>
                <td>{r.priority}</td>
                <td>{JSON.stringify(r.criteria)}</td>
                <td>{JSON.stringify(r.actions)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
};

export default RoutesPage;
