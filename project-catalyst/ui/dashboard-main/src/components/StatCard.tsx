interface StatCardProps {
  title: string;
  value: string;
  helper: string;
}

const StatCard = ({ title, value, helper }: StatCardProps) => (
  <div className="card">
    <h3>{title}</h3>
    <p>{value}</p>
    <small>{helper}</small>
  </div>
);

export default StatCard;
