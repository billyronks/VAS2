const nodes = [
  { name: 'Display USSD Menu', description: 'Present nested menu options' },
  { name: 'Play Prompt', description: 'Play audio prompt to caller' },
  { name: 'Collect Input', description: 'Gather DTMF digits or text' },
  { name: 'API Call', description: 'Invoke external REST/gRPC endpoint' },
  { name: 'Decision Split', description: 'Branch logic using expressions' },
  { name: 'Fallback Channel', description: 'Failover to SMS or chat app' }
];

const NodePalette = () => (
  <aside className="palette">
    <h2>Node Library</h2>
    <div className="node-grid">
      {nodes.map(node => (
        <div key={node.name} className="node-card">
          <strong>{node.name}</strong>
          <p>{node.description}</p>
        </div>
      ))}
    </div>
  </aside>
);

export default NodePalette;
