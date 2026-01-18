/**
 * LiteGate JavaScript/TypeScript SDK
 *
 * @example
 * ```ts
 * import { LiteGateClient } from '@litegate/sdk';
 *
 * const client = new LiteGateClient({
 *   sdkKey: 'your-sdk-key',
 *   baseURL: 'https://your-litegate-server.com',
 * });
 *
 * await client.start();
 *
 * const isEnabled = client.boolValue('my-feature', false, { key: 'user-123' });
 * ```
 */

export interface LiteGateConfig {
  /** Server-side SDK key for local evaluation */
  sdkKey?: string;
  /** Client-side publishable key for remote evaluation */
  clientKey?: string;
  /** LiteGate server URL. Defaults to http://localhost:8080 */
  baseURL?: string;
  /** Polling interval in milliseconds. Defaults to 30000 (30 seconds) */
  pollingInterval?: number;
  /** Enable SSE streaming for real-time updates */
  enableStreaming?: boolean;
  /** Enable local evaluation (requires sdkKey) */
  enableLocalEvaluation?: boolean;
  /** Request timeout in milliseconds. Defaults to 10000 */
  timeout?: number;
  /** Called when the client is ready */
  onReady?: () => void;
  /** Called when an error occurs */
  onError?: (error: Error) => void;
  /** Called when a flag changes (streaming only) */
  onFlagChange?: (flagKey: string) => void;
}

export interface EvaluationContext {
  /** Primary user/entity key */
  key: string;
  /** Additional attributes */
  attributes?: Record<string, unknown>;
  /** Additional entities for multi-context evaluation */
  entities?: Record<string, EntityContext>;
}

export interface EntityContext {
  key: string;
  attributes?: Record<string, unknown>;
}

export interface EvaluationResult {
  flagKey: string;
  value: unknown;
  ruleId?: string;
  ruleName?: string;
  reason: string;
}

export interface FlagDefinition {
  id: string;
  key: string;
  name: string;
  type: 'boolean' | 'string' | 'number' | 'json';
  defaultValue: unknown;
  hashingAttribute: string;
  environments: Record<string, FlagEnvironment>;
  rules: Rule[];
}

export interface FlagEnvironment {
  enabled: boolean;
  rolloutPercentage?: number;
}

export interface Rule {
  id: string;
  name: string;
  condition: string;
  serveValue: unknown;
  rolloutPercentage?: number;
  priority: number;
}

import { Engine } from './engine';

export class LiteGateClient {
  private config: Required<Omit<LiteGateConfig, 'onReady' | 'onError' | 'onFlagChange'>> & Pick<LiteGateConfig, 'onReady' | 'onError' | 'onFlagChange'>;
  private definitions: Map<string, FlagDefinition> = new Map();
  private engine: Engine;
  private ready = false;
  private readyPromise: Promise<void>;
  private readyResolve!: () => void;
  private pollingTimer?: ReturnType<typeof setInterval>;
  private eventSource?: EventSource;
  private abortController?: AbortController;

  constructor(config: LiteGateConfig) {
    if (!config.sdkKey && !config.clientKey) {
      throw new Error('Either sdkKey or clientKey must be provided');
    }

    this.config = {
      sdkKey: config.sdkKey ?? '',
      clientKey: config.clientKey ?? '',
      baseURL: config.baseURL ?? 'http://localhost:8080',
      pollingInterval: config.pollingInterval ?? 30000,
      enableStreaming: config.enableStreaming ?? false,
      enableLocalEvaluation: config.enableLocalEvaluation ?? true,
      timeout: config.timeout ?? 10000,
      onReady: config.onReady,
      onError: config.onError,
      onFlagChange: config.onFlagChange,
    };

    this.engine = new Engine();

    this.readyPromise = new Promise((resolve) => {
      this.readyResolve = resolve;
    });
  }

  /**
   * Start the client. This fetches initial flag definitions and
   * begins polling or streaming for updates.
   */
  async start(): Promise<void> {
    try {
      await this.refreshDefinitions();
      this.ready = true;
      this.readyResolve();
      this.config.onReady?.();
    } catch (error) {
      this.config.onError?.(error as Error);
    }

    if (this.config.enableStreaming) {
      this.startStreaming();
    } else if (this.config.pollingInterval > 0) {
      this.startPolling();
    }
  }

  /**
   * Stop the client and clean up resources.
   */
  stop(): void {
    if (this.pollingTimer) {
      clearInterval(this.pollingTimer);
      this.pollingTimer = undefined;
    }
    if (this.eventSource) {
      this.eventSource.close();
      this.eventSource = undefined;
    }
    if (this.abortController) {
      this.abortController.abort();
      this.abortController = undefined;
    }
  }

  /**
   * Wait until the client is ready.
   */
  async waitForReady(): Promise<void> {
    return this.readyPromise;
  }

  /**
   * Check if the client is ready.
   */
  isReady(): boolean {
    return this.ready;
  }

  /**
   * Get a boolean flag value.
   */
  boolValue(flagKey: string, defaultValue: boolean, context: EvaluationContext): boolean {
    const result = this.evaluate(flagKey, context);
    if (result?.value === undefined || result?.value === null) {
      return defaultValue;
    }
    if (typeof result.value === 'boolean') {
      return result.value;
    }
    return defaultValue;
  }

  /**
   * Get a string flag value.
   */
  stringValue(flagKey: string, defaultValue: string, context: EvaluationContext): string {
    const result = this.evaluate(flagKey, context);
    if (result?.value === undefined || result?.value === null) {
      return defaultValue;
    }
    if (typeof result.value === 'string') {
      return result.value;
    }
    return defaultValue;
  }

  /**
   * Get a number flag value.
   */
  numberValue(flagKey: string, defaultValue: number, context: EvaluationContext): number {
    const result = this.evaluate(flagKey, context);
    if (result?.value === undefined || result?.value === null) {
      return defaultValue;
    }
    if (typeof result.value === 'number') {
      return result.value;
    }
    return defaultValue;
  }

  /**
   * Get a JSON flag value.
   */
  jsonValue<T>(flagKey: string, defaultValue: T, context: EvaluationContext): T {
    const result = this.evaluate(flagKey, context);
    if (result?.value === undefined || result?.value === null) {
      return defaultValue;
    }
    return result.value as T;
  }

  /**
   * Evaluate a flag and return the full result.
   */
  evaluate(flagKey: string, context: EvaluationContext): EvaluationResult | null {
    if (this.config.enableLocalEvaluation) {
      const def = this.definitions.get(flagKey);
      if (def) {
        return this.evaluateLocal(def, context);
      }
    }
    return null;
  }

  /**
   * Evaluate a flag remotely (async).
   */
  async evaluateAsync(flagKey: string, context: EvaluationContext): Promise<EvaluationResult> {
    const response = await this.fetch('/sdk/v1/evaluate', {
      method: 'POST',
      body: JSON.stringify({
        flagKey,
        context: this.buildContext(context),
      }),
    });

    return response.json();
  }

  /**
   * Get all flag values.
   */
  allFlags(context: EvaluationContext): Record<string, unknown> {
    const flags: Record<string, unknown> = {};

    for (const [key, def] of this.definitions) {
      const result = this.evaluateLocal(def, context);
      flags[key] = result.value;
    }

    return flags;
  }

  private evaluateLocal(def: FlagDefinition, context: EvaluationContext): EvaluationResult {
    const result: EvaluationResult = {
      flagKey: def.key,
      value: def.defaultValue,
      reason: 'default',
    };

    // Find the first environment (SDKs typically work with one environment)
    const envId = Object.keys(def.environments)[0];
    if (!envId) {
      result.reason = 'no_environment';
      return result;
    }

    const envSettings = def.environments[envId];
    if (!envSettings?.enabled) {
      result.reason = 'disabled';
      return result;
    }

    // Check flag-level rollout
    if (envSettings.rolloutPercentage !== undefined && envSettings.rolloutPercentage < 100) {
      const hash = this.hashString(`${def.key}:${context.key}`);
      const score = (hash % 10000) / 100;
      if (score > envSettings.rolloutPercentage) {
        result.reason = 'rollout_excluded';
        return result;
      }
    }

    // Prepare attributes (flattened context) for evaluation
    const evalData: Record<string, unknown> = {
      user: {
        key: context.key,
        ...context.attributes,
      },
    };

    if (context.entities) {
      for (const [entityName, entity] of Object.entries(context.entities)) {
        evalData[entityName] = {
          key: entity.key,
          ...entity.attributes,
        };
      }
    }

    // Evaluate rules using the local engine
    for (const rule of def.rules) {
      try {
        if (this.engine.evaluate(rule.condition, evalData)) {
          // Check rule-level rollout
          if (rule.rolloutPercentage !== undefined && rule.rolloutPercentage < 100) {
            const hash = this.hashString(`${rule.id}:${context.key}`);
            const score = (hash % 10000) / 100;
            if (score > rule.rolloutPercentage) {
              continue; // Rule matched but rollout excluded, continue to next rule
            }
          }

          result.value = rule.serveValue;
          result.ruleId = rule.id;
          result.ruleName = rule.name;
          result.reason = 'rule_match';
          return result;
        }
      } catch (e) {
        console.warn(`Failed to evaluate rule "${rule.name}" for flag "${def.key}":`, e);
      }
    }

    return result;
  }

  private hashString(str: string): number {
    let hash = 0;
    for (let i = 0; i < str.length; i++) {
      const char = str.charCodeAt(i);
      hash = ((hash << 5) - hash) + char;
      hash = hash & hash;
    }
    return Math.abs(hash);
  }

  private buildContext(context: EvaluationContext): Record<string, unknown> {
    const entities: Record<string, EntityContext> = {
      user: {
        key: context.key,
        attributes: context.attributes ?? {},
      },
      ...context.entities,
    };

    return { entities };
  }

  private async refreshDefinitions(): Promise<void> {
    if (!this.config.sdkKey) {
      return; // Client-side SDK doesn't fetch definitions
    }

    const response = await this.fetch('/sdk/v1/definitions');
    const defs: FlagDefinition[] = await response.json();

    this.definitions.clear();
    for (const def of defs) {
      this.definitions.set(def.key, def);
    }
  }

  private startPolling(): void {
    this.pollingTimer = setInterval(async () => {
      try {
        await this.refreshDefinitions();
      } catch (error) {
        this.config.onError?.(error as Error);
      }
    }, this.config.pollingInterval);
  }

  private startStreaming(): void {
    const url = `${this.config.baseURL}/sdk/v1/stream`;

    // Use EventSource for SSE
    if (typeof EventSource !== 'undefined') {
      // Browser environment
      const headers = new Headers();
      headers.set('Authorization', `Bearer ${this.config.sdkKey || this.config.clientKey}`);

      // EventSource doesn't support custom headers, so we need to use fetch for SSE in browser
      // For now, fall back to polling if we can't do streaming properly
      this.config.onError?.(new Error('EventSource with custom headers not supported, falling back to polling'));
      this.startPolling();
      return;
    }

    // Node.js environment - would need eventsource package
    this.config.onError?.(new Error('SSE streaming requires EventSource polyfill in Node.js'));
    this.startPolling();
  }

  private async fetch(path: string, options: RequestInit = {}): Promise<Response> {
    const controller = new AbortController();
    const timeout = setTimeout(() => controller.abort(), this.config.timeout);

    try {
      const response = await fetch(`${this.config.baseURL}${path}`, {
        ...options,
        signal: controller.signal,
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${this.config.sdkKey || this.config.clientKey}`,
          ...options.headers,
        },
      });

      if (!response.ok) {
        throw new Error(`HTTP ${response.status}: ${response.statusText}`);
      }

      return response;
    } finally {
      clearTimeout(timeout);
    }
  }
}

// Export types
export type { LiteGateConfig as Config };

// Default export
export default LiteGateClient;
