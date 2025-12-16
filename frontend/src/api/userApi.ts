// 用户服务API

// 用户注册接口
export interface RegisterData {
  username: string;
  email: string;
  password: string;
}

// 用户登录接口
export interface LoginData {
  email: string;
  password: string;
}

// 用户信息接口
export interface UserInfo {
  id: number;
  username: string;
  email: string;
  created_at: string;
  updated_at: string;
}

// 注册用户
export const register = async (data: RegisterData): Promise<UserInfo> => {
  const response = await fetch('/api/v1/users/register', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    throw new Error('注册失败');
  }

  return response.json();
};

// 用户登录
export const login = async (data: LoginData): Promise<{ token: string; user: UserInfo }> => {
  const response = await fetch('/api/v1/users/login', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    throw new Error('登录失败');
  }

  const result = await response.json();
  // 保存token到本地存储
  localStorage.setItem('token', result.token);
  return result;
};

// 获取当前用户信息
export const getCurrentUser = async (): Promise<UserInfo> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch('/api/v1/users/profile', {
    headers: {
      'Authorization': `Bearer ${token}`,
    },
  });

  if (!response.ok) {
    throw new Error('获取用户信息失败');
  }

  return response.json();
};

// 更新用户信息
export const updateUser = async (data: Partial<UserInfo>): Promise<UserInfo> => {
  const token = localStorage.getItem('token');
  if (!token) {
    throw new Error('未登录');
  }

  const response = await fetch('/api/v1/users/profile', {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
    },
    body: JSON.stringify(data),
  });

  if (!response.ok) {
    throw new Error('更新用户信息失败');
  }

  return response.json();
};

// 注销登录
export const logout = (): void => {
  localStorage.removeItem('token');
};
