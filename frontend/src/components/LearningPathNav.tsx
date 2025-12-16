import React from 'react';

// 学习路径节点接口
interface PathNode {
  id: string;
  title: string;
  description: string;
  isCompleted: boolean;
  isCurrent: boolean;
  children?: PathNode[];
}

// 学习路径导航组件属性
interface LearningPathNavProps {
  nodes: PathNode[];
  onNodeClick: (nodeId: string) => void;
}

const LearningPathNav: React.FC<LearningPathNavProps> = ({ nodes, onNodeClick }) => {
  // 渲染单个节点
  const renderNode = (node: PathNode) => {
    return (
      <li 
        key={node.id} 
        className={`path-node ${node.isCompleted ? 'completed' : ''} ${node.isCurrent ? 'current' : ''}`}
        onClick={() => onNodeClick(node.id)}
      >
        <div className="node-title">{node.title}</div>
        <div className="node-description">{node.description}</div>
        {node.children && node.children.length > 0 && (
          <ul className="node-children">
            {node.children.map(child => (
              <li 
                key={child.id} 
                className={`node-child ${child.isCompleted ? 'completed' : ''}`}
                onClick={() => onNodeClick(child.id)}
              >
                <div className="node-title">{child.title}</div>
              </li>
            ))}
          </ul>
        )}
      </li>
    );
  };

  return (
    <div className="learning-path-nav">
      <h2>学习路径</h2>
      <ul className="path-nodes">
        {nodes.map(node => renderNode(node))}
      </ul>
    </div>
  );
};

export default LearningPathNav;
