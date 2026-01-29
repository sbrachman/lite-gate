export interface User {
  id: string;
  email: string;
  name: string;
  avatarUrl: string;
  provider?: string;
  createdAt: string;
  lastLoginAt?: string;
}

export interface Organization {
  id: string;
  name: string;
  slug: string;
  isPersonal: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface OrganizationMember {
  id: string;
  organizationId: string;
  userId: string;
  role: 'owner' | 'admin' | 'member';
  createdAt: string;
  user?: User;
}

export interface Project {
  id: string;
  organizationId: string;
  name: string;
  key: string;
  createdAt: string;
  updatedAt: string;
}

export interface Environment {
  id: string;
  projectId: string;
  key: string;
  name: string;
  color: string;
  sdkKey: string;
  rawSdkKey?: string;
  clientKey: string;
  rawClientKey?: string;
  createdAt: string;
}

export type FlagType = 'boolean' | 'string' | 'number' | 'json';

export interface Flag {
  id: string;
  projectId: string;
  key: string;
  name: string;
  description: string;
  type: FlagType;
  defaultValue: unknown;
  createdAt: string;
  updatedAt: string;
  deletedAt?: string;
}

export interface FlagWithEnv extends Flag {
  enabled: boolean;
  rolloutPercentage?: number;
  rules: Rule[];
}

export interface Rule {
  id: string;
  flagId: string;
  environmentId: string;
  priority: number;
  name: string;
  condition: string;
  serveValue?: unknown;
  segmentIds?: string[];
  createdAt: string;
}

export interface Segment {
  id: string;
  projectId: string;
  key: string;
  name: string;
  description: string;
  rules: SegmentRule[];
  createdAt: string;
  updatedAt: string;
}

export interface SegmentRule {
  id: string;
  segmentId: string;
  condition: string;
  priority: number;
}

export interface AuditLog {
  id: string;
  userId?: string;
  user?: User;
  action: string;
  entityType: string;
  entityId: string;
  entityName: string;
  changes?: Record<string, unknown>;
  createdAt: string;
}

export interface FlagVersion {
  id: string;
  flagId: string;
  version: number;
  snapshot: Record<string, unknown>;
  createdBy?: string;
  createdAt: string;
  comment?: string;
}

export type ScheduledChangeType = 'enable' | 'disable' | 'rollout';
export type ScheduledChangeStatus = 'pending' | 'executed' | 'cancelled' | 'failed';

export interface ScheduledChange {
  id: string;
  flagId: string;
  environmentId: string;
  changeType: ScheduledChangeType;
  changeValue?: { percentage?: number };
  scheduledAt: string;
  executedAt?: string;
  status: ScheduledChangeStatus;
  createdBy?: string;
  createdAt: string;
  errorMessage?: string;
}

export type WebhookEventType =
  | 'flag.created'
  | 'flag.updated'
  | 'flag.deleted'
  | 'flag.toggled'
  | 'rule.created'
  | 'rule.updated'
  | 'rule.deleted';

export interface Webhook {
  id: string;
  projectId: string;
  name: string;
  url: string;
  secret?: string;
  events: WebhookEventType[];
  enabled: boolean;
  createdBy?: string;
  createdAt: string;
  updatedAt: string;
}

export interface WebhookDelivery {
  id: string;
  webhookId: string;
  eventType: WebhookEventType;
  payload: Record<string, unknown>;
  responseStatus?: number;
  responseBody?: string;
  success: boolean;
  attempts: number;
  createdAt: string;
}

// Analytics types
export type PeriodType = 'hour' | 'day' | 'week';

export interface TimeSeriesPoint {
  timestamp: string;
  value: number;
}

export interface FlagUsage {
  flagId: string;
  flagKey: string;
  flagName: string;
  evaluations: number;
  uniqueUsers: number;
  variationCounts: Record<string, number>;
}

export interface AnalyticsSummary {
  totalEvaluations: number;
  uniqueUsers: number;
  activeFlags: number;
  evaluationsPerFlag: Record<string, number>;
  topFlags: FlagUsage[];
  evaluationsOverTime: TimeSeriesPoint[];
}

export interface FlagStats {
  flagId: string;
  environmentId: string;
  totalEvaluations: number;
  uniqueUsers: number;
  variationCounts: Record<string, number>;
  reasonCounts: Record<string, number>;
}

export interface TimeSeriesResponse {
  flagId: string;
  environmentId: string;
  granularity: PeriodType;
  startTime: string;
  endTime: string;
  data: TimeSeriesPoint[];
}
