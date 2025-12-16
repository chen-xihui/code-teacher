// 实践环境服务API

// 实践环境接口
export interface PracticeEnvironment {
  id: string;
  userId: number;
  type: string;
  containerId: string;
  status: string;
  createdAt: string;
  updatedAt: string;
}

// 创建实践环境
export const createPracticeEnvironment = async (type: string): Promise<PracticeEnvironment> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch('/api/practice/environments', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
    },
    body: JSON.stringify({ type }),
  });

  if (!response.ok) {
    throw new Error('创建实践环境失败');
  }

  return response.json();
};

// 获取用户的实践环境列表
export const getPracticeEnvironments = async (): Promise<PracticeEnvironment[]> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch('/api/practice/environments', {
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error('获取实践环境列表失败');
  }

  return response.json();
};

// 获取实践环境详情
export const getPracticeEnvironment = async (id: string): Promise<PracticeEnvironment> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch(`/api/practice/environments/${id}`, {
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error('获取实践环境详情失败');
  }

  return response.json();
};

// 启动实践环境
export const startPracticeEnvironment = async (id: string): Promise<void> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch(`/api/practice/environments/${id}/start`, {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error('启动实践环境失败');
  }
};

// 停止实践环境
export const stopPracticeEnvironment = async (id: string): Promise<void> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch(`/api/practice/environments/${id}/stop`, {
    method: 'POST',
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error('停止实践环境失败');
  }
};

// 删除实践环境
export const deletePracticeEnvironment = async (id: string): Promise<void> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch(`/api/practice/environments/${id}`, {
    method: 'DELETE',
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error('删除实践环境失败');
  }
};

// 在实践环境中执行命令
export const executeCommand = async (id: string, command: string[]): Promise<string> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch(`/api/practice/environments/${id}/execute`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
    },
    body: JSON.stringify({ command }),
  });

  if (!response.ok) {
    throw new Error('执行命令失败');
  }

  return response.text();
};

// 获取实践环境日志
export const getEnvironmentLogs = async (id: string): Promise<string> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch(`/api/practice/environments/${id}/logs`, {
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error('获取日志失败');
  }

  return response.text();
};
