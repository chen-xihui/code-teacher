import React, { useState } from 'react';

// 定义教程步骤接口
interface TutorialStep {
  id: string;
  title: string;
  content: string;
  codeExample?: string;
  task?: string;
  isCompleted?: boolean;
}

// 定义教程组件属性接口
interface InteractiveTutorialProps {
  tutorial: {
    id: string;
    title: string;
    description: string;
    steps: TutorialStep[];
  };
  onStepComplete: (stepId: string) => void;
  onTaskSubmit: (stepId: string, code: string) => void;
}

const InteractiveTutorial: React.FC<InteractiveTutorialProps> = ({
  tutorial,
  onStepComplete,
  onTaskSubmit
}) => {
  const [currentStepIndex, setCurrentStepIndex] = useState(0);
  const [userCode, setUserCode] = useState('');
  const [showHint, setShowHint] = useState(false);

  const currentStep = tutorial.steps[currentStepIndex];
  const isLastStep = currentStepIndex === tutorial.steps.length - 1;

  // 处理下一步
  const handleNext = () => {
    if (!isLastStep) {
      setCurrentStepIndex(prev => prev + 1);
      setUserCode('');
      setShowHint(false);
    }
  };

  // 处理上一步
  const handlePrevious = () => {
    if (currentStepIndex > 0) {
      setCurrentStepIndex(prev => prev - 1);
      setUserCode('');
      setShowHint(false);
    }
  };

  // 处理步骤完成
  const handleCompleteStep = () => {
    onStepComplete(currentStep.id);
    if (isLastStep) {
      // 可以添加教程完成的逻辑
    } else {
      handleNext();
    }
  };

  // 处理任务提交
  const handleTaskSubmit = () => {
    onTaskSubmit(currentStep.id, userCode);
    handleCompleteStep();
  };

  return (
    <div className="interactive-tutorial">
      <div className="tutorial-header">
        <h2>{tutorial.title}</h2>
        <p>{tutorial.description}</p>
        <div className="progress-bar">
          <div
            className="progress"
            style={{ width: `${((currentStepIndex + 1) / tutorial.steps.length) * 100}%` }}
          />
        </div>
        <div className="step-info">
          <span>步骤 {currentStepIndex + 1} / {tutorial.steps.length}</span>
        </div>
      </div>

      <div className="tutorial-content">
        <div className="step-content">
          <h3>{currentStep.title}</h3>
          <div className="content-text">
            {/* 使用dangerouslySetInnerHTML允许显示HTML内容 */}
            <div dangerouslySetInnerHTML={{ __html: currentStep.content }} />
          </div>

          {currentStep.codeExample && (
            <div className="code-example">
              <h4>代码示例：</h4>
              <pre><code>{currentStep.codeExample}</code></pre>
            </div>
          )}

          {currentStep.task && (
            <div className="task-section">
              <h4>你的任务：</h4>
              <p>{currentStep.task}</p>
              <div className="code-editor">
                <textarea
                  value={userCode}
                  onChange={(e) => setUserCode(e.target.value)}
                  placeholder="在此输入你的代码..."
                  rows={10}
                />
              </div>
              <button
                className="hint-button"
                onClick={() => setShowHint(!showHint)}
              >
                {showHint ? '隐藏提示' : '显示提示'}
              </button>
              {showHint && (
                <div className="hint">
                  <p>提示：尝试使用所学的概念来解决这个问题。</p>
                </div>
              )}
              <button
                className="submit-button"
                onClick={handleTaskSubmit}
                disabled={!userCode.trim()}
              >
                提交任务
              </button>
            </div>
          )}
        </div>
      </div>

      <div className="tutorial-navigation">
        <button
          className="nav-button"
          onClick={handlePrevious}
          disabled={currentStepIndex === 0}
        >
          上一步
        </button>
        {!currentStep.task && (
          <button className="nav-button next-button" onClick={handleCompleteStep}>
            {isLastStep ? '完成教程' : '完成步骤'}
          </button>
        )}
      </div>
    </div>
  );
};

export default InteractiveTutorial;
