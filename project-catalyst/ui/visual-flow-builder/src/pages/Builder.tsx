import FlowCanvas from '../components/FlowCanvas';
import NodePalette from '../components/NodePalette';

const BuilderPage = () => {
  return (
    <div className="app-shell">
      <NodePalette />
      <FlowCanvas />
    </div>
  );
};

export default BuilderPage;
