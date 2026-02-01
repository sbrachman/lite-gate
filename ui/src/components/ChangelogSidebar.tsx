import { Fragment } from 'react';
import { Transition } from '@headlessui/react';
import {
  XMarkIcon,
  ArrowUturnLeftIcon,
  PlusIcon,
  PencilIcon,
  TrashIcon,
  ArrowsUpDownIcon,
  CheckIcon,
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

function DiffDisplay({ original, updated }: { original?: unknown; updated?: unknown }) {
  const formatValue = (value: unknown): string => {
    if (value === undefined || value === null) return '';
    if (typeof value === 'object') return JSON.stringify(value, null, 2);
    return String(value);
  };

  const originalStr = formatValue(original);
  const updatedStr = formatValue(updated);

  if (!originalStr && !updatedStr) return null;

  return (
    <div className="mt-2 text-xs font-mono bg-dark-bg-primary rounded p-2 space-y-1 overflow-x-auto">
      {originalStr && (
        <div className="text-accent-red">
          <span className="select-none opacity-50">- </span>
          {originalStr.split('\n').map((line, i) => (
            <span key={i}>
              {line}
              {i < originalStr.split('\n').length - 1 && <br />}
            </span>
          ))}
        </div>
      )}
      {updatedStr && (
        <div className="text-accent-green">
          <span className="select-none opacity-50">+ </span>
          {updatedStr.split('\n').map((line, i) => (
            <span key={i}>
              {line}
              {i < updatedStr.split('\n').length - 1 && <br />}
            </span>
          ))}
        </div>
      )}
    </div>
  );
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
          </div>
          <button
            onClick={onRevert}
            className="text-dark-text-muted hover:text-dark-text-primary transition-colors p-1 -m-1"
            title="Revert this change"
          >
            <ArrowUturnLeftIcon className="h-3.5 w-3.5" />
          </button>
        </div>

        {/* Entity name */}
        <p className="text-sm text-dark-text-primary font-medium truncate">
          {change.entityType === 'rule' ? 'Rule: ' : ''}
          {change.entityName}
        </p>

        {/* Diff */}
        {(change.originalValue !== undefined || change.newValue !== undefined) && (
          <DiffDisplay original={change.originalValue} updated={change.newValue} />
        )}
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
      <aside className="fixed right-0 top-0 bottom-0 w-80 bg-dark-bg-secondary border-l border-dark-border-subtle z-40 flex flex-col">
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
