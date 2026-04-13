export interface AdminMe {
  email: string;
  mcp_url: string;
}

export interface InviteCreated {
  token: string;
  url: string;
}

export interface UserApi {
  id: string;
  name: string;
  description: string;
  method: string;
  url: string;
  headers: Record<string, string>;
  created_at: string;
}

export interface CreateApiRequest {
  name: string;
  description: string;
  method: string;
  url: string;
  headers: Record<string, string>;
}

export const api = {
  async requestCode(email: string): Promise<void> {
    const res = await fetch('/api/auth/request-code', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email }),
    });
    if (!res.ok) throw new Error('Failed to send code');
  },

  async verifyCode(email: string, code: string): Promise<void> {
    const res = await fetch('/api/auth/verify-code', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, code }),
    });
    if (!res.ok) throw new Error('Invalid or expired code');
  },

  async logout(): Promise<void> {
    await fetch('/api/logout', { method: 'POST' });
  },

  async getMe(): Promise<AdminMe> {
    const res = await fetch('/api/admin/me');
    if (res.status === 401) throw new Error('Unauthorized');
    return res.json();
  },

  async validateInvite(token: string): Promise<void> {
    const res = await fetch(`/api/invite/${token}`);
    if (!res.ok) throw new Error('Invite not found or already used');
  },

  async requestInviteCode(token: string, email: string): Promise<void> {
    const res = await fetch(`/api/invite/${token}/code`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email }),
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error((body as { error?: string }).error ?? 'Failed to send code');
    }
  },

  async verifyInviteCode(token: string, email: string, code: string): Promise<void> {
    const res = await fetch(`/api/invite/${token}/verify`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, code }),
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error((body as { error?: string }).error ?? 'Invalid or expired code');
    }
  },

  async createInvite(): Promise<InviteCreated> {
    const res = await fetch('/api/admin/invites', { method: 'POST' });
    if (!res.ok) throw new Error('Failed to create invite');
    return res.json();
  },

  async listApis(): Promise<UserApi[]> {
    const res = await fetch('/api/admin/apis');
    if (!res.ok) throw new Error('Failed to list APIs');
    return res.json();
  },

  async createApi(data: CreateApiRequest): Promise<UserApi> {
    const res = await fetch('/api/admin/apis', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error((body as { error?: string }).error ?? 'Failed to create API');
    }
    return res.json();
  },

  async updateApi(id: string, data: CreateApiRequest): Promise<UserApi> {
    const res = await fetch(`/api/admin/apis/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    if (!res.ok) {
      const body = await res.json().catch(() => ({}));
      throw new Error((body as { error?: string }).error ?? 'Failed to update API');
    }
    return res.json();
  },

  async deleteApi(id: string): Promise<void> {
    const res = await fetch(`/api/admin/apis/${id}`, { method: 'DELETE' });
    if (!res.ok) throw new Error('Failed to delete API');
  },
};
