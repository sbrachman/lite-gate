import { useState, useMemo } from 'react';
import {
  DndContext,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  DragEndEvent,
  DragStartEvent,
  DragOverlay,
} from '@dnd-kit/core';
import {
  arrayMove,
  SortableContext,
  sortableKeyboardCoordinates,
  useSortable,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import {
  Bars2Icon,
  EllipsisHorizontalIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  PencilIcon,
  DocumentDuplicateIcon,
  TrashIcon,
} from '@heroicons/react/24/outline';
import { Menu, Transition } from '@headlessui/react';
import { Fragment } from 'react';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';
import { Badge } from './ui/Badge';
import type { Rule } from '../types';
import type { PendingChange } from '../hooks/usePendingChanges';

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

interface DraggableRuleListProps {
  rules: Rule[];
  onReorder: (rules: Rule[]) => void;
  onEdit: (rule: Rule) => void;
  onDuplicate: (rule: Rule) => void;
  onDelete: (rule: Rule) => void;
  getChangeForRule?: (ruleId: string) => PendingChange | undefined;
}

interface SortableRuleItemProps {
  rule: Rule;
  onEdit: () => void;
  onDuplicate: () => void;
  onDelete: () => void;
  pendingChange?: PendingChange;
  isNew?: boolean;
}

function SortableRuleItem({
  rule,
  onEdit,
  onDuplicate,
  onDelete,
  pendingChange,
  isNew,
}: SortableRuleItemProps) {
  const [expanded, setExpanded] = useState(false);

  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: rule.id });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
  };

  const getBorderColor = () => {
    if (pendingChange?.type === 'added' || isNew) return 'border-l-accent-green';
    if (pendingChange?.type === 'modified') return 'border-l-accent-amber';
    if (pendingChange?.type === 'removed') return 'border-l-accent-red';
    if (pendingChange?.type === 'reordered') return 'border-l-accent-blue';
    return 'border-l-transparent';
  };

  return (
    <div
      ref={setNodeRef}
      style={style}
      className={cn(
        'group bg-dark-bg-secondary border border-dark-border-subtle rounded-md transition-all',
        'border-l-2',
        getBorderColor(),
        isDragging && 'opacity-50 scale-[1.02] shadow-lg z-10',
        pendingChange?.type === 'removed' && 'opacity-50'
      )}
    >
      <div className="flex items-center gap-3 p-3">
        {/* Drag Handle */}
        <button
          className="cursor-grab active:cursor-grabbing text-dark-text-muted hover:text-dark-text-secondary opacity-0 group-hover:opacity-100 transition-opacity touch-none"
          {...attributes}
          {...listeners}
        >
          <Bars2Icon className="h-4 w-4" />
        </button>

        {/* Priority Badge */}
        <Badge variant="neutral" size="sm" className="font-mono">
          {rule.priority}
        </Badge>

        {/* Rule Name & Condition Preview */}
        <div className="flex-1 min-w-0">
          <div className="flex items-center gap-2">
            <span className="text-sm font-medium text-dark-text-primary truncate">
              {rule.name || `Rule ${rule.priority}`}
            </span>
            {pendingChange?.type === 'added' && (
              <Badge variant="success" size="sm">NEW</Badge>
            )}
            {pendingChange?.type === 'modified' && (
              <Badge variant="warning" size="sm">MODIFIED</Badge>
            )}
          </div>
          <p className="text-xs text-dark-text-muted font-mono truncate mt-0.5">
            {rule.condition || 'No condition'}
          </p>
        </div>

        {/* Expand/Collapse */}
        <button
          onClick={() => setExpanded(!expanded)}
          className="p-1 text-dark-text-muted hover:text-dark-text-secondary transition-colors"
        >
          {expanded ? (
            <ChevronUpIcon className="h-4 w-4" />
          ) : (
            <ChevronDownIcon className="h-4 w-4" />
          )}
        </button>

        {/* Actions Menu */}
        <Menu as="div" className="relative">
          <Menu.Button className="p-1 text-dark-text-muted hover:text-dark-text-secondary transition-colors">
            <EllipsisHorizontalIcon className="h-5 w-5" />
          </Menu.Button>
          <Transition
            as={Fragment}
            enter="transition ease-out duration-100"
            enterFrom="transform opacity-0 scale-95"
            enterTo="transform opacity-100 scale-100"
            leave="transition ease-in duration-75"
            leaveFrom="transform opacity-100 scale-100"
            leaveTo="transform opacity-0 scale-95"
          >
            <Menu.Items className="absolute right-0 z-10 mt-1 w-36 origin-top-right rounded-md bg-dark-bg-elevated border border-dark-border-subtle shadow-lg focus:outline-none">
              <div className="py-1">
                <Menu.Item>
                  {({ active }) => (
                    <button
                      onClick={onEdit}
                      className={cn(
                        'flex w-full items-center gap-2 px-3 py-1.5 text-sm',
                        active ? 'bg-dark-bg-tertiary text-dark-text-primary' : 'text-dark-text-secondary'
                      )}
                    >
                      <PencilIcon className="h-4 w-4" />
                      Edit
                    </button>
                  )}
                </Menu.Item>
                <Menu.Item>
                  {({ active }) => (
                    <button
                      onClick={onDuplicate}
                      className={cn(
                        'flex w-full items-center gap-2 px-3 py-1.5 text-sm',
                        active ? 'bg-dark-bg-tertiary text-dark-text-primary' : 'text-dark-text-secondary'
                      )}
                    >
                      <DocumentDuplicateIcon className="h-4 w-4" />
                      Duplicate
                    </button>
                  )}
                </Menu.Item>
                <Menu.Item>
                  {({ active }) => (
                    <button
                      onClick={onDelete}
                      className={cn(
                        'flex w-full items-center gap-2 px-3 py-1.5 text-sm',
                        active ? 'bg-dark-bg-tertiary text-accent-red' : 'text-accent-red'
                      )}
                    >
                      <TrashIcon className="h-4 w-4" />
                      Delete
                    </button>
                  )}
                </Menu.Item>
              </div>
            </Menu.Items>
          </Transition>
        </Menu>
      </div>

      {/* Expanded Content */}
      {expanded && (
        <div className="px-3 pb-3 pt-0 border-t border-dark-border-subtle mt-2">
          <div className="pt-3 space-y-3">
            {/* Full Condition */}
            <div>
              <span className="text-xs font-medium text-dark-text-muted uppercase tracking-wider">
                Condition
              </span>
              <pre className="mt-1 text-sm font-mono text-dark-text-secondary bg-dark-bg-primary rounded p-2 overflow-x-auto">
                {rule.condition || 'true'}
              </pre>
            </div>

            {/* Serve Value */}
            {rule.serveValue !== undefined && (
              <div>
                <span className="text-xs font-medium text-dark-text-muted uppercase tracking-wider">
                  Serve Value
                </span>
                <pre className="mt-1 text-sm font-mono text-accent-green bg-dark-bg-primary rounded p-2">
                  {JSON.stringify(rule.serveValue, null, 2)}
                </pre>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

function RuleItemOverlay({ rule }: { rule: Rule }) {
  return (
    <div className="bg-dark-bg-secondary border border-dark-border-focus rounded-md shadow-xl scale-[1.02] opacity-90">
      <div className="flex items-center gap-3 p-3">
        <Bars2Icon className="h-4 w-4 text-dark-text-muted" />
        <Badge variant="neutral" size="sm" className="font-mono">
          {rule.priority}
        </Badge>
        <div className="flex-1 min-w-0">
          <span className="text-sm font-medium text-dark-text-primary truncate">
            {rule.name || `Rule ${rule.priority}`}
          </span>
        </div>
      </div>
    </div>
  );
}

export default function DraggableRuleList({
  rules,
  onReorder,
  onEdit,
  onDuplicate,
  onDelete,
  getChangeForRule,
}: DraggableRuleListProps) {
  const [activeId, setActiveId] = useState<string | null>(null);

  const sensors = useSensors(
    useSensor(PointerSensor, {
      activationConstraint: {
        distance: 8,
      },
    }),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  const activeRule = useMemo(
    () => rules.find((r) => r.id === activeId),
    [activeId, rules]
  );

  const handleDragStart = (event: DragStartEvent) => {
    setActiveId(event.active.id as string);
  };

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;
    setActiveId(null);

    if (over && active.id !== over.id) {
      const oldIndex = rules.findIndex((r) => r.id === active.id);
      const newIndex = rules.findIndex((r) => r.id === over.id);

      const reorderedRules = arrayMove(rules, oldIndex, newIndex).map(
        (rule, index) => ({
          ...rule,
          priority: index + 1,
        })
      );

      onReorder(reorderedRules);
    }
  };

  if (rules.length === 0) {
    return (
      <div className="text-center py-12 bg-dark-bg-secondary border border-dark-border-subtle rounded-md border-dashed">
        <div className="h-12 w-12 mx-auto mb-3 rounded-full bg-dark-bg-tertiary flex items-center justify-center">
          <svg
            className="h-6 w-6 text-dark-text-muted"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={1.5}
              d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"
            />
          </svg>
        </div>
        <p className="text-sm text-dark-text-secondary">No rules configured</p>
        <p className="text-xs text-dark-text-muted mt-1">
          Add a rule to target specific users
        </p>
      </div>
    );
  }

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      onDragStart={handleDragStart}
      onDragEnd={handleDragEnd}
    >
      <SortableContext items={rules.map((r) => r.id)} strategy={verticalListSortingStrategy}>
        <div className="space-y-2">
          {rules.map((rule) => (
            <SortableRuleItem
              key={rule.id}
              rule={rule}
              onEdit={() => onEdit(rule)}
              onDuplicate={() => onDuplicate(rule)}
              onDelete={() => onDelete(rule)}
              pendingChange={getChangeForRule?.(rule.id)}
            />
          ))}
        </div>
      </SortableContext>

      <DragOverlay>
        {activeRule ? <RuleItemOverlay rule={activeRule} /> : null}
      </DragOverlay>
    </DndContext>
  );
}
