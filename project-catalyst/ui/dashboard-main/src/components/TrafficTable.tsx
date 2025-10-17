const rows = [
  { channel: 'SMS', tps: '60,450', delivery: '98.2%', latency: '34 ms' },
  { channel: 'WhatsApp', tps: '21,780', delivery: '99.1%', latency: '42 ms' },
  { channel: 'RCS', tps: '9,110', delivery: '97.6%', latency: '55 ms' },
  { channel: 'USSD', tps: '7,400', delivery: '99.9%', latency: '22 ms' }
];

const TrafficTable = () => (
  <table className="table">
    <thead>
      <tr>
        <th>Channel</th>
        <th>TPS</th>
        <th>Delivery Rate</th>
        <th>Latency</th>
      </tr>
    </thead>
    <tbody>
      {rows.map(row => (
        <tr key={row.channel}>
          <td>{row.channel}</td>
          <td>{row.tps}</td>
          <td>{row.delivery}</td>
          <td>{row.latency}</td>
        </tr>
      ))}
    </tbody>
  </table>
);

export default TrafficTable;
