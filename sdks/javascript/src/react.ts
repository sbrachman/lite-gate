/**
 * LiteGate React Integration
 *
 * @example
 * ```tsx
 * import { LiteGateProvider, useFlag, useLiteGate } from '@litegate/sdk/react';
 *
 * function App() {
 *   return (
 *     <LiteGateProvider
 *       config={{ sdkKey: 'your-sdk-key' }}
 *       context={{ key: 'user-123' }}
 *     >
 *       <MyComponent />
 *     </LiteGateProvider>
 *   );
 * }
 *
 * function MyComponent() {
 *   const isEnabled = useFlag('my-feature', false);
 *   return <div>{isEnabled ? 'Enabled!' : 'Disabled'}</div>;
 * }
 * ```
 */

import {
  createContext,
  useContext,
  useEffect,
  useState,
  useMemo,
  useCallback,
  type ReactNode,
} from 'react';
import { LiteGateClient, type LiteGateConfig, type EvaluationContext } from './index';

interface LiteGateContextValue {
  client: LiteGateClient | null;
  isReady: boolean;
  context: EvaluationContext;
  setContext: (context: EvaluationContext) => void;
}

const LiteGateContext = createContext<LiteGateContextValue | null>(null);

export interface LiteGateProviderProps {
  /** SDK configuration */
  config: LiteGateConfig;
  /** Initial evaluation context */
  context: EvaluationContext;
  /** Children to render */
  children: ReactNode;
  /** Render while loading */
  loadingComponent?: ReactNode;
}

/**
 * Provider component that initializes the LiteGate client and provides
 * context to child components.
 */
export function LiteGateProvider({
  config,
  context: initialContext,
  children,
  loadingComponent,
}: LiteGateProviderProps): JSX.Element {
  const [client, setClient] = useState<LiteGateClient | null>(null);
  const [isReady, setIsReady] = useState(false);
  const [context, setContext] = useState<EvaluationContext>(initialContext);

  useEffect(() => {
    const liteGateClient = new LiteGateClient({
      ...config,
      onReady: () => {
        setIsReady(true);
        config.onReady?.();
      },
      onError: config.onError,
      onFlagChange: config.onFlagChange,
    });

    setClient(liteGateClient);
    liteGateClient.start();

    return () => {
      liteGateClient.stop();
    };
  }, [config.sdkKey, config.clientKey, config.baseURL]);

  const value = useMemo<LiteGateContextValue>(
    () => ({ client, isReady, context, setContext }),
    [client, isReady, context]
  );

  if (!isReady && loadingComponent) {
    return <>{loadingComponent}</>;
  }

  return (
    <LiteGateContext.Provider value={value}>
      {children}
    </LiteGateContext.Provider>
  );
}

/**
 * Hook to access the LiteGate client and context.
 */
export function useLiteGate(): LiteGateContextValue {
  const context = useContext(LiteGateContext);
  if (!context) {
    throw new Error('useLiteGate must be used within a LiteGateProvider');
  }
  return context;
}

/**
 * Hook to get a boolean flag value.
 *
 * @param flagKey - The flag key
 * @param defaultValue - Default value if flag is not found
 * @returns The flag value
 */
export function useFlag(flagKey: string, defaultValue: boolean): boolean {
  const { client, isReady, context } = useLiteGate();

  return useMemo(() => {
    if (!client || !isReady) {
      return defaultValue;
    }
    return client.boolValue(flagKey, defaultValue, context);
  }, [client, isReady, context, flagKey, defaultValue]);
}

/**
 * Hook to get a string flag value.
 */
export function useStringFlag(flagKey: string, defaultValue: string): string {
  const { client, isReady, context } = useLiteGate();

  return useMemo(() => {
    if (!client || !isReady) {
      return defaultValue;
    }
    return client.stringValue(flagKey, defaultValue, context);
  }, [client, isReady, context, flagKey, defaultValue]);
}

/**
 * Hook to get a number flag value.
 */
export function useNumberFlag(flagKey: string, defaultValue: number): number {
  const { client, isReady, context } = useLiteGate();

  return useMemo(() => {
    if (!client || !isReady) {
      return defaultValue;
    }
    return client.numberValue(flagKey, defaultValue, context);
  }, [client, isReady, context, flagKey, defaultValue]);
}

/**
 * Hook to get a JSON flag value.
 */
export function useJsonFlag<T>(flagKey: string, defaultValue: T): T {
  const { client, isReady, context } = useLiteGate();

  return useMemo(() => {
    if (!client || !isReady) {
      return defaultValue;
    }
    return client.jsonValue(flagKey, defaultValue, context);
  }, [client, isReady, context, flagKey, defaultValue]);
}

/**
 * Hook to get all flag values.
 */
export function useAllFlags(): Record<string, unknown> {
  const { client, isReady, context } = useLiteGate();

  return useMemo(() => {
    if (!client || !isReady) {
      return {};
    }
    return client.allFlags(context);
  }, [client, isReady, context]);
}

/**
 * Hook to update the evaluation context.
 */
export function useSetContext(): (context: EvaluationContext) => void {
  const { setContext } = useLiteGate();
  return useCallback(setContext, [setContext]);
}

/**
 * Hook to check if the client is ready.
 */
export function useIsReady(): boolean {
  const { isReady } = useLiteGate();
  return isReady;
}

// Re-export types
export type { LiteGateConfig, EvaluationContext } from './index';
