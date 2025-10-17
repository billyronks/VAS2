import { useMemo, useState } from 'react';

type FlowStep = {
  id: string;
  label: string;
  type: 'ussd' | 'ivr' | 'api' | 'decision';
  next: string[];
};

const defaultSteps: FlowStep[] = [
  { id: 'start', label: 'Start Session', type: 'ussd', next: ['menu'] },
  { id: 'menu', label: 'Display Menu', type: 'ussd', next: ['balance', 'support'] },
  { id: 'balance', label: 'Fetch Balance API', type: 'api', next: ['end'] },
  { id: 'support', label: 'Route to IVR Queue', type: 'ivr', next: ['end'] },
  { id: 'end', label: 'End Session', type: 'decision', next: [] }
];

const FlowCanvas = () => {
  const [steps] = useState(defaultSteps);
  const edges = useMemo(() => steps.flatMap(step => step.next.map(target => ({ from: step.id, to: target }))), [steps]);

  return (
    <section className="canvas">
      <div className="flow-editor">
        <h2>Flow Preview</h2>
        <p>Drag-and-drop composition backed by JSON schema and policy validation.</p>
        <div>
          {steps.map(step => (
            <div key={step.id} className="node-card" style={{ marginBottom: '12px' }}>
              <strong>{step.label}</strong>
              <p>Type: {step.type.toUpperCase()}</p>
              <small>Next: {step.next.join(', ') || 'Complete'}</small>
            </div>
          ))}
        </div>
      </div>
      <div className="flow-stats">
        <div>
          <h3>Validation</h3>
          <p>All transitions resolved</p>
        </div>
        <div>
          <h3>Published Versions</h3>
          <p>v3.2.1 · Last deployed 2h ago</p>
        </div>
        <div>
          <h3>Connections</h3>
          <p>{edges.length} edges</p>
        </div>
      </div>
    </section>
  );
};

export default FlowCanvas;
