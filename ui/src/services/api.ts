import type {
  Project,
  Environment,
  Flag,
  FlagWithEnv,
  Rule,
  Segment,
  User,
  Organization,
  OrganizationMember,
  AuditLog,
  FlagVersion,
  ScheduledChange,
  ScheduledChangeType,
  Webhook,
  WebhookDelivery,
  WebhookEventType,
  AnalyticsSummary,
  FlagUsage,
  FlagStats,
  TimeSeriesResponse,
  PeriodType,
} from '../types';

const API_BASE = '/api/v1';

async function request<T>(url: string, options?: RequestInit): Promise<T> {
  const token = localStorage.getItem('token');
  const headers: HeadersInit = {
    'Content-Type': 'application/json',
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
  };

  const response = await fetch(url, {
    ...options,
    headers: { ...headers, ...options?.headers },
  });

  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: 'Unknown error' }));
    throw new Error(error.error || 'Request failed');
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json();
}

// Auth
export const auth = {
  me: () => request<User>('/auth/me'),
  logout: () => request<void>('/auth/logout', { method: 'POST' }),
  login: (email: string, password: string) =>
    request<{ token: string; user: User }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),
  register: (email: string, password: string, name: string) =>
    request<{ token: string; user: User }>('/auth/register', {
      method: 'POST',
      body: JSON.stringify({ email, password, name }),
    }),
};

// Organizations
export const organizations = {
  list: () => request<Organization[]>(`${API_BASE}/organizations`),
  get: (id: string) => request<Organization>(`${API_BASE}/organizations/${id}`),
  create: (data: { name: string; slug: string; isPersonal?: boolean }) =>
    request<Organization>(`${API_BASE}/organizations`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (id: string, data: Partial<{ name: string }>) =>
    request<Organization>(`${API_BASE}/organizations/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (id: string) =>
    request<void>(`${API_BASE}/organizations/${id}`, { method: 'DELETE' }),
  listMembers: (orgId: string) =>
    request<OrganizationMember[]>(`${API_BASE}/organizations/${orgId}/members`),
  addMember: (orgId: string, data: { userId: string; role: string }) =>
    request<OrganizationMember>(`${API_BASE}/organizations/${orgId}/members`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  updateMemberRole: (orgId: string, memberId: string, role: string) =>
    request<void>(`${API_BASE}/organizations/${orgId}/members/${memberId}`, {
      method: 'PUT',
      body: JSON.stringify({ role }),
    }),
  removeMember: (orgId: string, memberId: string) =>
    request<void>(`${API_BASE}/organizations/${orgId}/members/${memberId}`, {
      method: 'DELETE',
    }),
};

// Projects
export const projects = {
  list: () => request<Project[]>(`${API_BASE}/projects`),
  get: (id: string) => request<Project>(`${API_BASE}/projects/${id}`),
  create: (data: { name: string; key: string; organizationId: string }) =>
    request<Project>(`${API_BASE}/projects`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (id: string, data: Partial<{ name: string; key: string }>) =>
    request<Project>(`${API_BASE}/projects/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (id: string) =>
    request<void>(`${API_BASE}/projects/${id}`, { method: 'DELETE' }),
};

// Environments
export const environments = {
  list: (projectId: string) =>
    request<Environment[]>(`${API_BASE}/projects/${projectId}/environments`),
  get: (id: string) => request<Environment>(`${API_BASE}/environments/${id}`),
  create: (projectId: string, data: { name: string; key: string; color: string }) =>
    request<Environment>(`${API_BASE}/projects/${projectId}/environments`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (id: string, data: Partial<{ name: string; color: string }>) =>
    request<Environment>(`${API_BASE}/environments/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (id: string) =>
    request<void>(`${API_BASE}/environments/${id}`, { method: 'DELETE' }),
  rotateKey: (id: string) =>
    request<Environment>(`${API_BASE}/environments/${id}/rotate-key`, {
      method: 'POST',
    }),
};

// Flags
export const flags = {
  list: (projectId: string, includeDeleted = false) => {
    const query = includeDeleted ? '?status=all' : '';
    return request<Flag[]>(`${API_BASE}/projects/${projectId}/flags${query}`);
  },
  get: (id: string) => request<Flag>(`${API_BASE}/flags/${id}`),
  getWithEnv: (id: string, envId: string) =>
    request<FlagWithEnv>(`${API_BASE}/flags/${id}/environments/${envId}`),
  create: (
    projectId: string,
    data: {
      name: string;
      key: string;
      description?: string;
      type: string;
      defaultValue: unknown;
    }
  ) =>
    request<Flag>(`${API_BASE}/projects/${projectId}/flags`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (id: string, data: Partial<{ name: string; description: string; defaultValue: unknown }>) =>
    request<Flag>(`${API_BASE}/flags/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (id: string) =>
    request<void>(`${API_BASE}/flags/${id}`, { method: 'DELETE' }),
  restore: (id: string) =>
    request<Flag>(`${API_BASE}/flags/${id}/restore`, { method: 'POST' }),
  toggle: (id: string, envId: string, enabled: boolean) =>
    request<{ enabled: boolean }>(`${API_BASE}/flags/${id}/toggle/${envId}`, {
      method: 'POST',
      body: JSON.stringify({ enabled }),
    }),
  // NOTE: addVariation, updateVariation, deleteVariation removed.
  // Variations are no longer supported. Use serveValue in rules instead.
  evaluate: (id: string, envId: string, context: any) =>
    request<any>(`${API_BASE}/flags/${id}/evaluate/${envId}`, {
      method: 'POST',
      body: JSON.stringify(context),
    }),
};

// Rules
export const rules = {
  list: (flagId: string, envId: string) =>
    request<Rule[]>(`${API_BASE}/flags/${flagId}/environments/${envId}/rules`),
  get: (id: string) => request<Rule>(`${API_BASE}/rules/${id}`),
  create: (
    flagId: string,
    envId: string,
    data: {
      name?: string;
      condition: string;
      serveValue?: unknown;
      segmentIds?: string[];
    }
  ) =>
    request<Rule>(`${API_BASE}/flags/${flagId}/environments/${envId}/rules`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (id: string, data: Partial<Rule>) =>
    request<Rule>(`${API_BASE}/rules/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (id: string) =>
    request<void>(`${API_BASE}/rules/${id}`, { method: 'DELETE' }),
  reorder: (flagId: string, envId: string, ruleIds: string[]) =>
    request<void>(`${API_BASE}/flags/${flagId}/environments/${envId}/rules/reorder`, {
      method: 'PUT',
      body: JSON.stringify({ ruleIds }),
    }),
  validate: (condition: string) =>
    request<{ valid: boolean; error?: string; parsed?: string }>(
      `${API_BASE}/rules/validate`,
      {
        method: 'POST',
        body: JSON.stringify({ condition }),
      }
    ),
};

// Segments
export const segments = {
  list: (projectId: string) =>
    request<Segment[]>(`${API_BASE}/projects/${projectId}/segments`),
  get: (id: string) => request<Segment>(`${API_BASE}/segments/${id}`),
  create: (
    projectId: string,
    data: {
      name: string;
      key: string;
      description?: string;
      rules?: { condition: string }[];
    }
  ) =>
    request<Segment>(`${API_BASE}/projects/${projectId}/segments`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (id: string, data: Partial<Segment>) =>
    request<Segment>(`${API_BASE}/segments/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (id: string) =>
    request<void>(`${API_BASE}/segments/${id}`, { method: 'DELETE' }),
  evaluate: (id: string, context: any) =>
    request<{ match: boolean }>(`${API_BASE}/segments/${id}/evaluate`, {
      method: 'POST',
      body: JSON.stringify(context),
    }),
};

// Audit Logs
export const auditLogs = {
  listByProject: (projectId: string, limit?: number) =>
    request<AuditLog[]>(`${API_BASE}/projects/${projectId}/audit${limit ? `?limit=${limit}` : ''}`),
  listByFlag: (flagId: string, limit?: number) =>
    request<AuditLog[]>(`${API_BASE}/flags/${flagId}/audit${limit ? `?limit=${limit}` : ''}`),
  listByRule: (ruleId: string, limit?: number) =>
    request<AuditLog[]>(`${API_BASE}/rules/${ruleId}/audit${limit ? `?limit=${limit}` : ''}`),
  listBySegment: (segmentId: string, limit?: number) =>
    request<AuditLog[]>(`${API_BASE}/segments/${segmentId}/audit${limit ? `?limit=${limit}` : ''}`),
};

// Flag Versions
export const flagVersions = {
  list: (flagId: string, limit?: number) =>
    request<FlagVersion[]>(`${API_BASE}/flags/${flagId}/versions${limit ? `?limit=${limit}` : ''}`),
  get: (flagId: string, version: number) =>
    request<FlagVersion>(`${API_BASE}/flags/${flagId}/versions/${version}`),
  create: (flagId: string, comment?: string) =>
    request<FlagVersion>(`${API_BASE}/flags/${flagId}/versions`, {
      method: 'POST',
      body: JSON.stringify({ comment }),
    }),
  restore: (flagId: string, version: number) =>
    request<Flag>(`${API_BASE}/flags/${flagId}/versions/restore`, {
      method: 'POST',
      body: JSON.stringify({ version }),
    }),
};

// Scheduled Changes
export const scheduledChanges = {
  list: (flagId: string, limit?: number) =>
    request<ScheduledChange[]>(`${API_BASE}/flags/${flagId}/schedule${limit ? `?limit=${limit}` : ''}`),
  get: (flagId: string, changeId: string) =>
    request<ScheduledChange>(`${API_BASE}/flags/${flagId}/schedule/${changeId}`),
  create: (
    flagId: string,
    data: {
      environmentId: string;
      changeType: ScheduledChangeType;
      changeValue?: { percentage?: number };
      scheduledAt: string;
    }
  ) =>
    request<ScheduledChange>(`${API_BASE}/flags/${flagId}/schedule`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  cancel: (flagId: string, changeId: string) =>
    request<void>(`${API_BASE}/flags/${flagId}/schedule/${changeId}`, {
      method: 'DELETE',
    }),
};

// Flag Rollout
export const flagRollout = {
  set: (flagId: string, envId: string, percentage: number | null) =>
    request<{ rolloutPercentage: number | null }>(`${API_BASE}/flags/${flagId}/rollout/${envId}`, {
      method: 'PUT',
      body: JSON.stringify({ rolloutPercentage: percentage }),
    }),
};

// Webhooks
export const webhooks = {
  list: (projectId: string) =>
    request<Webhook[]>(`${API_BASE}/projects/${projectId}/webhooks`),
  get: (webhookId: string) =>
    request<Webhook>(`${API_BASE}/webhooks/${webhookId}`),
  create: (
    projectId: string,
    data: {
      name: string;
      url: string;
      secret?: string;
      events: WebhookEventType[];
    }
  ) =>
    request<Webhook>(`${API_BASE}/projects/${projectId}/webhooks`, {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  update: (
    webhookId: string,
    data: Partial<{
      name: string;
      url: string;
      secret: string;
      events: WebhookEventType[];
      enabled: boolean;
    }>
  ) =>
    request<Webhook>(`${API_BASE}/webhooks/${webhookId}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  delete: (webhookId: string) =>
    request<void>(`${API_BASE}/webhooks/${webhookId}`, { method: 'DELETE' }),
  listDeliveries: (webhookId: string, limit?: number) =>
    request<WebhookDelivery[]>(`${API_BASE}/webhooks/${webhookId}/deliveries${limit ? `?limit=${limit}` : ''}`),
  listEventTypes: () =>
    request<WebhookEventType[]>(`${API_BASE}/webhooks/events`),
};

// Analytics
export const analytics = {
  getProjectSummary: (projectId: string, environmentId?: string, startTime?: string, endTime?: string) => {
    const params = new URLSearchParams();
    if (environmentId) params.append('environmentId', environmentId);
    if (startTime) params.append('startTime', startTime);
    if (endTime) params.append('endTime', endTime);
    const query = params.toString() ? `?${params.toString()}` : '';
    return request<AnalyticsSummary>(`${API_BASE}/projects/${projectId}/analytics${query}`);
  },
  getTopFlags: (projectId: string, environmentId?: string, startTime?: string, endTime?: string, limit?: number) => {
    const params = new URLSearchParams();
    if (environmentId) params.append('environmentId', environmentId);
    if (startTime) params.append('startTime', startTime);
    if (endTime) params.append('endTime', endTime);
    if (limit) params.append('limit', limit.toString());
    const query = params.toString() ? `?${params.toString()}` : '';
    return request<FlagUsage[]>(`${API_BASE}/projects/${projectId}/analytics/top-flags${query}`);
  },
  getFlagStats: (flagId: string, environmentId: string, startTime?: string, endTime?: string) => {
    const params = new URLSearchParams();
    params.append('environmentId', environmentId);
    if (startTime) params.append('startTime', startTime);
    if (endTime) params.append('endTime', endTime);
    return request<FlagStats>(`${API_BASE}/flags/${flagId}/analytics?${params.toString()}`);
  },
  getBatchFlagStats: (
    projectId: string,
    environmentId: string,
    flagIds: string[],
    startTime?: string,
    endTime?: string
  ) => {
    const params = new URLSearchParams();
    params.append('environmentId', environmentId);
    params.append('flagIds', flagIds.join(','));
    if (startTime) params.append('startTime', startTime);
    if (endTime) params.append('endTime', endTime);
    return request<Record<string, FlagStats>>(`${API_BASE}/projects/${projectId}/analytics/flags/batch-stats?${params.toString()}`);
  },
  getFlagTimeSeries: (
    flagId: string,
    environmentId: string,
    startTime?: string,
    endTime?: string,
    granularity?: PeriodType
  ) => {
    const params = new URLSearchParams();
    params.append('environmentId', environmentId);
    if (startTime) params.append('startTime', startTime);
    if (endTime) params.append('endTime', endTime);
    if (granularity) params.append('granularity', granularity);
    return request<TimeSeriesResponse>(`${API_BASE}/flags/${flagId}/analytics/timeseries?${params.toString()}`);
  },
};
