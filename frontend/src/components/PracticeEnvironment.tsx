import React, { useState, useEffect } from 'react';

// 定义实践环境接口
interface PracticeEnvironmentData {
  id: string;
  name: string;
  description?: string;
  status: 'running' | 'stopped' | 'creating' | 'error';
  image: string;
  createdAt: string;
  lastAccessed?: string;
  ports: Array<{ containerPort?: number; container?: number; hostPort?: number; host?: number }>;
  volumes?: Array<{ containerPath?: string; container?: string; hostPath?: string; host?: string }>;
  volumeMounts?: Array<{ containerPath?: string; container?: string; hostPath?: string; host?: string }>;
  error?: string;
  errorMessage?: string;
  containerId?: string;
}

// 定义组件属性接口
interface PracticeEnvironmentProps {
  environment: PracticeEnvironmentData;
  onControl?: (action: 'start' | 'stop' | 'restart') => void;
  onTerminalCommand?: (command: string) => void;
}

const PracticeEnvironment: React.FC<PracticeEnvironmentProps> = ({
  environment,
  onControl,
  onTerminalCommand
}) => {

  const [terminalInput, setTerminalInput] = useState('');
  const [terminalOutput, setTerminalOutput] = useState<string[]>([]);

  // 初始化终端输出
  useEffect(() => {
    setTerminalOutput([
      `Welcome to ${environment.name}`,
      'Type your commands below...'
    ]);
  }, [environment.name]);

  // 处理环境状态变更
  const handleStatusChange = async (newStatus: 'start' | 'stop' | 'restart') => {
    if (!environment || !onControl) return;

    try {
      // 调用父组件传递的控制函数
      onControl(newStatus);
    } catch (error) {
      console.error('Failed to change environment status:', error);
    }
  };

  // 处理终端命令
  const handleTerminalSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!terminalInput.trim() || !environment) return;

    const command = terminalInput;
    setTerminalOutput(prev => [...prev, `$ ${command}`]);
    setTerminalInput('');

    // 调用父组件传递的终端命令处理函数
    if (onTerminalCommand) {
      onTerminalCommand(command);
    }

    // 模拟命令执行
    setTimeout(() => {
      const mockOutput = mockTerminalResponse(command);
      setTerminalOutput(prev => [...prev, mockOutput]);
    }, 500);
  };

  // 模拟终端响应
  const mockTerminalResponse = (command: string): string => {
    if (command === 'ls') {
      return 'Dockerfile  main.go  go.mod  go.sum';
    } else if (command === 'node --version' || command === 'npm --version') {
      return 'v18.18.0';
    } else if (command === 'pwd') {
      return '/app';
    } else if (command.startsWith('cd ')) {
      return '';
    } else if (command === 'cat main.go') {
      return 'package main\n\nimport "fmt"\n\nfunc main() {\n    fmt.Println("Hello, World!")\n}';
    } else {
      return `bash: ${command}: command not found`;
    }
  };

  // 如果没有提供环境数据，显示加载状态
  if (!environment) {
    return <div className="practice-environment-loading">加载实践环境中...</div>;
  }

  return (
    <div className="practice-environment">
      <div className="environment-header">
        <h2>{environment.name}</h2>
        <div className={`status-indicator status-${environment.status}`}>
          {environment.status === 'running' && '运行中'}
          {environment.status === 'stopped' && '已停止'}
          {environment.status === 'creating' && '创建中'}
          {environment.status === 'error' && '错误'}
        </div>
      </div>

      <div className="environment-info">
        <div className="info-section">
          <h3>环境信息</h3>
          <div className="info-grid">
            <div className="info-item">
              <span className="label">镜像:</span>
              <span className="value">{environment.image}</span>
            </div>
            {environment.containerId && (
                <div className="info-item">
                  <span className="label">容器ID:</span>
                  <span className="value">{environment.containerId.substring(0, 12)}...</span>
                </div>
              )}
            <div className="info-item">
              <span className="label">创建时间:</span>
              <span className="value">{new Date(environment.createdAt).toLocaleString()}</span>
            </div>
          </div>
        </div>

        <div className="info-section">
          <h3>端口映射</h3>
          <table className="ports-table">
            <thead>
              <tr>
                <th>容器端口</th>
                <th>主机端口</th>
              </tr>
            </thead>
            <tbody>
              {environment.ports.map((port, index) => (
                <tr key={index}>
                  <td>{port.containerPort || port.container}</td>
                  <td>{port.hostPort || port.host}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {((environment.volumes && environment.volumes.length > 0) || 
          (environment.volumeMounts && environment.volumeMounts.length > 0)) && (
          <div className="info-section">
            <h3>数据卷挂载</h3>
            <table className="volumes-table">
              <thead>
                <tr>
                  <th>容器路径</th>
                  <th>主机路径</th>
                </tr>
              </thead>
              <tbody>
                {[...(environment.volumes || []), ...(environment.volumeMounts || [])].map((mount, index) => (
                  <tr key={index}>
                    <td>{mount.containerPath || mount.container}</td>
                    <td>{mount.hostPath || mount.host}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>

      <div className="environment-actions">
        {environment.status === 'stopped' && (
          <button 
            className="action-button start-button" 
            onClick={() => handleStatusChange('start')}
          >
            启动环境
          </button>
        )}
        {environment.status === 'running' && (
          <button 
            className="action-button stop-button" 
            onClick={() => handleStatusChange('stop')}
          >
            停止环境
          </button>
        )}
        {(environment.status === 'running' || environment.status === 'stopped') && (
          <button 
            className="action-button restart-button" 
            onClick={() => handleStatusChange('restart')}
          >
            重启环境
          </button>
        )}
      </div>

      {(environment.status === 'error' && (environment.error || environment.errorMessage)) && (
        <div className="error-message">
          <h3>错误信息</h3>
          <p>{environment.error || environment.errorMessage}</p>
        </div>
      )}

      <div className="terminal-section">
        <h3>终端</h3>
        <div className="terminal">
          <div className="terminal-output">
            {terminalOutput.map((line, index) => (
              <div key={index} className="terminal-line">{line}</div>
            ))}
          </div>
          <form className="terminal-input-form" onSubmit={handleTerminalSubmit}>
            <span className="prompt">$</span>
            <input
              type="text"
              value={terminalInput}
              onChange={(e) => setTerminalInput(e.target.value)}
              placeholder="输入命令..."
              className="terminal-input"
              autoFocus
            />
          </form>
        </div>
      </div>
    </div>
  );
};

export default PracticeEnvironment;
