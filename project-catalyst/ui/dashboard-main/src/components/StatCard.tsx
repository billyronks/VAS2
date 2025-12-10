interface StatCardProps {
  title: string;
  value: string;
  helper: string;
}

const StatCard = ({ title, value, helper }: StatCardProps) => (
  <div className="card">
    <h3>{title}</h3>
    <p>{value}</p>
    <div style={{ color: 'var(--text-muted)', fontSize: '0.875rem', marginTop: '0.5rem' }}>{helper}</div>
  </div>
);

export default StatCard;
