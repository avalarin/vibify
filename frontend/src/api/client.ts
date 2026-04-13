export interface AdminMe {
  username: string;
  mcp_url: string;
}

export const api = {
  async login(username: string, password: string): Promise<void> {
    const res = await fetch('/api/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });
    if (!res.ok) throw new Error('Invalid credentials');
  },

  async logout(): Promise<void> {
    await fetch('/api/logout', { method: 'POST' });
  },

  async getMe(): Promise<AdminMe> {
    const res = await fetch('/api/admin/me');
    if (res.status === 401) throw new Error('Unauthorized');
    return res.json();
  },
};
