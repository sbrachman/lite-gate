import { useState, useCallback, useEffect } from 'react';

export type ChangeType = 'added' | 'modified' | 'removed' | 'reordered';

export interface PendingChange<T = unknown> {
  id: string;
  type: ChangeType;
  entityType: 'rule' | 'flag' | 'segment' | 'rollout';
  entityId: string;
  entityName: string;
  originalValue?: T;
  newValue?: T;
  timestamp: number;
}

const STORAGE_KEY = 'litegate_pending_changes';

function loadFromStorage(): Record<string, PendingChange[]> {
  try {
    const stored = localStorage.getItem(STORAGE_KEY);
    return stored ? JSON.parse(stored) : {};
  } catch {
    return {};
  }
}

function saveToStorage(data: Record<string, PendingChange[]>) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(data));
  } catch (e) {
    console.error('Failed to save pending changes:', e);
  }
}

export function usePendingChanges(flagId: string | null) {
  const [changes, setChanges] = useState<PendingChange[]>([]);

  // Load changes for current flag from localStorage
  useEffect(() => {
    if (!flagId) {
      setChanges([]);
      return;
    }

    const stored = loadFromStorage();
    setChanges(stored[flagId] || []);
  }, [flagId]);

  // Persist changes to localStorage
  const persistChanges = useCallback((newChanges: PendingChange[]) => {
    if (!flagId) return;

    const stored = loadFromStorage();
    if (newChanges.length === 0) {
      delete stored[flagId];
    } else {
      stored[flagId] = newChanges;
    }
    saveToStorage(stored);
  }, [flagId]);

  const addChange = useCallback(<T>(change: Omit<PendingChange<T>, 'id' | 'timestamp'>) => {
    setChanges(prev => {
      // Check if there's already a change for this entity
      const existingIndex = prev.findIndex(c => c.entityId === change.entityId);

      const newChange: PendingChange<T> = {
        ...change,
        id: `${change.entityId}-${Date.now()}`,
        timestamp: Date.now(),
      };

      let newChanges: PendingChange[];

      if (existingIndex >= 0) {
        // If original change was 'added' and we're modifying, keep as 'added'
        // If we're removing something that was 'added', remove it entirely
        const existing = prev[existingIndex];

        if (existing.type === 'added' && change.type === 'removed') {
          // Remove completely - never saved
          newChanges = prev.filter((_, i) => i !== existingIndex);
        } else if (existing.type === 'added') {
          // Keep as added but update value
          newChanges = [...prev];
          newChanges[existingIndex] = {
            ...newChange,
            type: 'added',
            originalValue: undefined,
          };
        } else {
          // Replace with new change, keeping original value
          newChanges = [...prev];
          newChanges[existingIndex] = {
            ...newChange,
            originalValue: existing.originalValue,
          };
        }
      } else {
        newChanges = [...prev, newChange];
      }

      persistChanges(newChanges);
      return newChanges;
    });
  }, [persistChanges]);

  const removeChange = useCallback((changeId: string) => {
    setChanges(prev => {
      const newChanges = prev.filter(c => c.id !== changeId);
      persistChanges(newChanges);
      return newChanges;
    });
  }, [persistChanges]);

  const revertChange = useCallback((changeId: string) => {
    // This just removes the pending change
    // The actual revert logic should be handled by the component
    removeChange(changeId);
  }, [removeChange]);

  const clearAllChanges = useCallback(() => {
    setChanges([]);
    persistChanges([]);
  }, [persistChanges]);

  const hasChanges = changes.length > 0;

  const getChangeForEntity = useCallback((entityId: string) => {
    return changes.find(c => c.entityId === entityId);
  }, [changes]);

  return {
    changes,
    addChange,
    removeChange,
    revertChange,
    clearAllChanges,
    hasChanges,
    getChangeForEntity,
    changeCount: changes.length,
  };
}

// Hook to warn user about unsaved changes on page leave
export function useUnsavedChangesWarning(hasChanges: boolean) {
  useEffect(() => {
    const handleBeforeUnload = (e: BeforeUnloadEvent) => {
      if (hasChanges) {
        e.preventDefault();
        e.returnValue = '';
      }
    };

    window.addEventListener('beforeunload', handleBeforeUnload);
    return () => window.removeEventListener('beforeunload', handleBeforeUnload);
  }, [hasChanges]);
}
