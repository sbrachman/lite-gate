import { Fragment, useMemo } from 'react';
import { Transition } from '@headlessui/react';
import {
  XMarkIcon,
  ArrowUturnLeftIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  ArrowsUpDownIcon,
  CheckIcon,
  ArrowLongRightIcon,
} from '@heroicons/react/24/outline';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';
import { Button } from './ui/Button';
import type { PendingChange, ChangeType } from '../hooks/usePendingChanges';

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

interface ChangelogSidebarProps {
  changes: PendingChange[];
  onRevert: (changeId: string) => void;
  onApplyAll: () => void;
  onDiscardAll: () => void;
  isApplying?: boolean;
}

const changeTypeConfig: Record<ChangeType, {
  label: string;
  icon: typeof PlusIcon;
  color: string;
  bgColor: string;
  borderColor: string;
}> = {
  added: {
    label: 'ADDED',
    icon: PlusIcon,
    color: 'text-accent-green',
    bgColor: 'bg-accent-green/10',
    borderColor: 'border-l-accent-green',
  },
  modified: {
    label: 'MODIFIED',
    icon: PencilIcon,
    color: 'text-accent-amber',
    bgColor: 'bg-accent-amber/10',
    borderColor: 'border-l-accent-amber',
  },
  removed: {
    label: 'REMOVED',
    icon: TrashIcon,
    color: 'text-accent-red',
    bgColor: 'bg-accent-red/10',
    borderColor: 'border-l-accent-red',
  },
  reordered: {
    label: 'REORDERED',
    icon: ArrowsUpDownIcon,
    color: 'text-accent-blue',
    bgColor: 'bg-accent-blue/10',
    borderColor: 'border-l-accent-blue',
  },
};

// Check if value looks like a UUID
function isUUID(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value);
}

// Format a rule or entity for display
function formatEntity(value: unknown): string {
  if (!value) return '';

  // If it's an object with a name, use that
  if (typeof value === 'object' && value !== null) {
    const obj = value as Record<string, unknown>;
    if (obj.name && typeof obj.name === 'string') {
      return obj.name;
    }
    // If it has a condition, show a summary
    if (obj.condition && typeof obj.condition === 'string') {
      const condition = obj.condition as string;
      return condition.length > 40 ? condition.substring(0, 40) + '...' : condition;
    }
  }

  // For simple strings that aren't UUIDs, return them
  if (typeof value === 'string' && !isUUID(value)) {
    return value;
  }

  return '';
}

// Extract names from an array of rules/objects
function extractNames(arr: unknown[]): string[] {
  return arr.map((item, index) => {
    if (typeof item === 'object' && item !== null) {
      const obj = item as Record<string, unknown>;
      return obj.name as string || `Rule ${index + 1}`;
    }
    return `Rule ${index + 1}`;
  });
}

interface DiffDisplayProps {
  original?: unknown;
  updated?: unknown;
  changeType: ChangeType;
}

function DiffDisplay({ original, updated, changeType }: DiffDisplayProps) {
  const content = useMemo(() => {
    // Handle reordering - show order change visually
    if (changeType === 'reordered' && Array.isArray(original) && Array.isArray(updated)) {
      const originalNames = extractNames(original);
      const updatedNames = extractNames(updated);

      return (
        <div className="mt-2 text-xs space-y-2">
          <div className="flex items-center gap-2 text-dark-text-muted">
            <span className="font-medium">Order changed:</span>
          </div>
          <div className="flex items-center gap-2">
            <div className="flex-1 p-2 bg-dark-bg-primary rounded border border-dark-border-subtle">
              {originalNames.map((name, i) => (
                <div key={i} className="flex items-center gap-1.5 text-dark-text-secondary">
                  <span className="text-dark-text-muted text-xxs w-4">{i + 1}.</span>
                  {name}
                </div>
              ))}
            </div>
            <ArrowLongRightIcon className="h-4 w-4 text-dark-text-muted flex-shrink-0" />
            <div className="flex-1 p-2 bg-dark-bg-primary rounded border border-accent-blue/30">
              {updatedNames.map((name, i) => (
                <div key={i} className="flex items-center gap-1.5 text-accent-blue">
                  <span className="text-accent-blue/60 text-xxs w-4">{i + 1}.</span>
                  {name}
                </div>
              ))}
            </div>
          </div>
        </div>
      );
    }

    // For added items, show what was added
    if (changeType === 'added' && updated) {
      const entityStr = formatEntity(updated);
      if (!entityStr) return null;

      return (
        <div className="mt-2 text-xs font-mono bg-dark-bg-primary rounded p-2">
          <div className="text-accent-green flex items-start gap-1">
            <PlusIcon className="h-3 w-3 mt-0.5 flex-shrink-0" />
            <span>{entityStr}</span>
          </div>
        </div>
      );
    }

    // For removed items, show what was removed
    if (changeType === 'removed' && original) {
      const entityStr = formatEntity(original);
      if (!entityStr) return null;

      return (
        <div className="mt-2 text-xs font-mono bg-dark-bg-primary rounded p-2">
          <div className="text-accent-red flex items-start gap-1">
            <TrashIcon className="h-3 w-3 mt-0.5 flex-shrink-0" />
            <span className="line-through opacity-75">{entityStr}</span>
          </div>
        </div>
      );
    }

    // For modifications, show a summary of changes
    if (changeType === 'modified' && original && updated) {
      const origObj = original as Record<string, unknown>;
      const updObj = updated as Record<string, unknown>;

      // Find changed fields
      const changedFields: { field: string; from: unknown; to: unknown }[] = [];

      for (const key of Object.keys(updObj)) {
        if (key === 'id' || key === 'createdAt' || key === 'updatedAt') continue;

        const origVal = origObj[key];
        const updVal = updObj[key];

        if (JSON.stringify(origVal) !== JSON.stringify(updVal)) {
          changedFields.push({ field: key, from: origVal, to: updVal });
        }
      }

      if (changedFields.length === 0) return null;

      return (
        <div className="mt-2 text-xs space-y-1">
          {changedFields.slice(0, 3).map(({ field, from, to }) => (
            <div key={field} className="bg-dark-bg-primary rounded p-2 space-y-0.5">
              <span className="text-dark-text-muted capitalize">{field.replace(/([A-Z])/g, ' $1').trim()}:</span>
              <div className="flex flex-col gap-0.5">
                <span className="text-accent-red line-through opacity-75 truncate">
                  {formatFieldValue(from)}
                </span>
                <span className="text-accent-green truncate">
                  {formatFieldValue(to)}
                </span>
              </div>
            </div>
          ))}
          {changedFields.length > 3 && (
            <p className="text-dark-text-muted text-center">
              +{changedFields.length - 3} more changes
            </p>
          )}
        </div>
      );
    }

    return null;
  }, [original, updated, changeType]);

  return content;
}

function formatFieldValue(value: unknown): string {
  if (value === null || value === undefined) return 'empty';
  if (typeof value === 'boolean') return value ? 'true' : 'false';
  if (typeof value === 'number') return String(value);
  if (typeof value === 'string') {
    if (isUUID(value)) return 'ID';
    return value.length > 50 ? value.substring(0, 50) + '...' : value;
  }
  if (Array.isArray(value)) {
    return `[${value.length} items]`;
  }
  if (typeof value === 'object') {
    return JSON.stringify(value).substring(0, 50) + '...';
  }
  return String(value);
}

function ChangeCard({
  change,
  onRevert,
  index,
}: {
  change: PendingChange;
  onRevert: () => void;
  index: number;
}) {
  const config = changeTypeConfig[change.type];
  const Icon = config.icon;

  return (
    <div
      className={cn(
        'bg-dark-bg-tertiary rounded-md border border-dark-border-subtle border-l-2 overflow-hidden',
        'animate-fade-in',
        config.borderColor
      )}
      style={{ animationDelay: `${index * 50}ms` }}
    >
      <div className="p-3">
        {/* Header */}
        <div className="flex items-center justify-between gap-2 mb-1">
          <div className="flex items-center gap-2">
            <span className={cn('flex items-center gap-1 text-xxs font-medium', config.color)}>
              <Icon className="h-3 w-3" />
              {config.label}
            </span>
            <span className="text-xxs text-dark-text-muted capitalize">
              {change.entityType}
            </span>
          </div>
          <button
            onClick={onRevert}
            className="text-dark-text-muted hover:text-dark-text-primary transition-colors p-1 -m-1 rounded hover:bg-dark-bg-elevated"
            title="Revert this change"
          >
            <ArrowUturnLeftIcon className="h-3.5 w-3.5" />
          </button>
        </div>

        {/* Entity name */}
        <p className="text-sm text-dark-text-primary font-medium truncate">
          {change.entityName}
        </p>

        {/* Diff */}
        <DiffDisplay
          original={change.originalValue}
          updated={change.newValue}
          changeType={change.type}
        />
      </div>
    </div>
  );
}

export default function ChangelogSidebar({
  changes,
  onRevert,
  onApplyAll,
  onDiscardAll,
  isApplying = false,
}: ChangelogSidebarProps) {
  const show = changes.length > 0;

  return (
    <Transition
      show={show}
      as={Fragment}
      enter="transition ease-out duration-250"
      enterFrom="translate-x-full opacity-0"
      enterTo="translate-x-0 opacity-100"
      leave="transition ease-in duration-200"
      leaveFrom="translate-x-0 opacity-100"
      leaveTo="translate-x-full opacity-0"
    >
      <aside className="fixed right-0 top-0 bottom-0 w-80 bg-dark-bg-secondary border-l border-dark-border-subtle z-40 flex flex-col shadow-xl">
        {/* Header */}
        <div className="flex-shrink-0 px-4 py-3 border-b border-dark-border-subtle">
          <div className="flex items-center gap-2 mb-3">
            <div className="h-2 w-2 rounded-full bg-accent-amber animate-pulse" />
            <h2 className="text-sm font-medium text-dark-text-primary">
              {changes.length} pending change{changes.length !== 1 ? 's' : ''}
            </h2>
          </div>

          <div className="flex gap-2">
            <Button
              onClick={onApplyAll}
              size="sm"
              variant="primary"
              className="flex-1"
              isLoading={isApplying}
            >
              <CheckIcon className="h-4 w-4" />
              Apply All
            </Button>
            <Button
              onClick={onDiscardAll}
              size="sm"
              variant="ghost"
              className="text-dark-text-muted hover:text-accent-red"
              disabled={isApplying}
            >
              <XMarkIcon className="h-4 w-4" />
            </Button>
          </div>
        </div>

        {/* Changes List */}
        <div className="flex-1 overflow-y-auto p-3 space-y-2">
          {changes.map((change, index) => (
            <ChangeCard
              key={change.id}
              change={change}
              onRevert={() => onRevert(change.id)}
              index={index}
            />
          ))}
        </div>

        {/* Footer hint */}
        <div className="flex-shrink-0 px-4 py-2 border-t border-dark-border-subtle">
          <p className="text-xxs text-dark-text-muted text-center">
            Press{' '}
            <kbd className="px-1 py-0.5 bg-dark-bg-tertiary rounded text-dark-text-secondary border border-dark-border-subtle">
              {navigator.platform.includes('Mac') ? '⌘' : 'Ctrl'}+Shift+S
            </kbd>{' '}
            to apply
          </p>
        </div>
      </aside>
    </Transition>
  );
}
