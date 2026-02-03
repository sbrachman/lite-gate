import { useState, useEffect } from 'react';
import { PlusIcon, TrashIcon } from '@heroicons/react/24/outline';
import clsx from 'clsx';
import type { Segment } from '../types';

// Predefined attributes that users can select from
const COMMON_ATTRIBUTES = [
  { value: 'user.id', label: 'User ID', type: 'string' },
  { value: 'user.email', label: 'User Email', type: 'string' },
  { value: 'user.country', label: 'Country', type: 'string' },
  { value: 'user.tier', label: 'User Tier', type: 'string' },
  { value: 'user.plan', label: 'Plan', type: 'string' },
  { value: 'user.age', label: 'Age', type: 'number' },
  { value: 'user.createdAt', label: 'Account Created', type: 'date' },
  { value: 'device.type', label: 'Device Type', type: 'string' },
  { value: 'device.os', label: 'Operating System', type: 'string' },
  { value: 'device.browser', label: 'Browser', type: 'string' },
  { value: 'context.environment', label: 'Environment', type: 'string' },
  { value: 'context.version', label: 'App Version', type: 'string' },
  { value: 'segment', label: 'Segment Membership', type: 'segment' },
  { value: 'custom', label: 'Custom Attribute...', type: 'custom' },
];

// Operators grouped by type
const OPERATORS = {
  string: [
    { value: '==', label: 'equals' },
    { value: '!=', label: 'does not equal' },
    { value: 'contains', label: 'contains' },
    { value: 'startsWith', label: 'starts with' },
    { value: 'endsWith', label: 'ends with' },
    { value: 'in', label: 'is one of' },
  ],
  number: [
    { value: '==', label: 'equals' },
    { value: '!=', label: 'does not equal' },
    { value: '>', label: 'greater than' },
    { value: '>=', label: 'greater than or equal' },
    { value: '<', label: 'less than' },
    { value: '<=', label: 'less than or equal' },
    { value: 'in', label: 'is one of' },
  ],
  date: [
    { value: '>', label: 'after' },
    { value: '>=', label: 'on or after' },
    { value: '<', label: 'before' },
    { value: '<=', label: 'on or before' },
  ],
  segment: [
    { value: 'in', label: 'is in' },
    { value: 'not_in', label: 'is not in' },
  ],
  custom: [
    { value: '==', label: 'equals' },
    { value: '!=', label: 'does not equal' },
    { value: '>', label: 'greater than' },
    { value: '>=', label: 'greater than or equal' },
    { value: '<', label: 'less than' },
    { value: '<=', label: 'less than or equal' },
    { value: 'contains', label: 'contains' },
    { value: 'in', label: 'is one of' },
  ],
};

import type { Condition, ConditionGroup } from '../utils/cel';

interface ConditionBuilderProps {
  onChange: (celExpression: string, groups: ConditionGroup[], segmentIds?: string[]) => void;
  initialGroups?: ConditionGroup[];
  segments?: Segment[];
  className?: string;
}

function generateId(): string {
  return Math.random().toString(36).substring(2, 9);
}

function getAttributeType(attribute: string): string {
  const attr = COMMON_ATTRIBUTES.find((a) => a.value === attribute);
  return attr?.type || 'custom';
}

import { groupsToCEL } from '../utils/cel';

export default function ConditionBuilder({
  onChange,
  initialGroups,
  segments,
  className,
}: ConditionBuilderProps) {
  const [groups, setGroups] = useState<ConditionGroup[]>(
    initialGroups || [
      {
        id: generateId(),
        logicOperator: 'AND',
        conditions: [
          {
            id: generateId(),
            attribute: 'user.country',
            operator: '==',
            value: '',
            valueType: 'string',
          },
        ],
      },
    ]
  );

  // Notify parent of changes
  useEffect(() => {
    const { cel, segmentIds } = groupsToCEL(groups);
    onChange(cel, groups, segmentIds);
  }, [groups, onChange]);

  const addGroup = () => {
    setGroups([
      ...groups,
      {
        id: generateId(),
        logicOperator: 'AND',
        conditions: [
          {
            id: generateId(),
            attribute: 'user.country',
            operator: '==',
            value: '',
            valueType: 'string',
          },
        ],
      },
    ]);
  };

  const removeGroup = (groupId: string) => {
    if (groups.length > 1) {
      setGroups(groups.filter((g) => g.id !== groupId));
    }
  };

  const addCondition = (groupId: string) => {
    setGroups(
      groups.map((g) => {
        if (g.id !== groupId) return g;
        return {
          ...g,
          conditions: [
            ...g.conditions,
            {
              id: generateId(),
              attribute: 'user.country',
              operator: '==',
              value: '',
              valueType: 'string' as const,
            },
          ],
        };
      })
    );
  };

  const removeCondition = (groupId: string, conditionId: string) => {
    setGroups(
      groups.map((g) => {
        if (g.id !== groupId) return g;
        if (g.conditions.length <= 1) return g;
        return {
          ...g,
          conditions: g.conditions.filter((c) => c.id !== conditionId),
        };
      })
    );
  };

  const updateCondition = (
    groupId: string,
    conditionId: string,
    updates: Partial<Condition>
  ) => {
    setGroups(
      groups.map((g) => {
        if (g.id !== groupId) return g;
        return {
          ...g,
          conditions: g.conditions.map((c) => {
            if (c.id !== conditionId) return c;

            // If attribute changes, reset operator and value type
            if (updates.attribute && updates.attribute !== c.attribute) {
              const attrType = getAttributeType(updates.attribute);
              const operators = OPERATORS[attrType as keyof typeof OPERATORS] || OPERATORS.custom;
              return {
                ...c,
                ...updates,
                operator: operators[0].value,
                valueType: attrType === 'number' ? 'number' : (attrType === 'segment' ? 'segment' : 'string'),
                customAttribute: updates.attribute === 'custom' ? '' : undefined,
                value: attrType === 'segment' ? (segments?.[0]?.id || '') : '',
              };
            }

            return { ...c, ...updates };
          }),
        };
      })
    );
  };

  const updateGroupLogic = (groupId: string, logicOperator: 'AND' | 'OR') => {
    setGroups(
      groups.map((g) => {
        if (g.id !== groupId) return g;
        return { ...g, logicOperator };
      })
    );
  };

  return (
    <div className={clsx('space-y-4', className)}>
      {groups.map((group, groupIndex) => (
        <div key={group.id} className="relative">
          {groupIndex > 0 && (
            <div className="flex items-center justify-center mb-2">
              <span className="px-3 py-1 text-xs font-medium bg-dark-bg-elevated text-dark-text-muted rounded-full border border-dark-border-subtle">
                AND
              </span>
            </div>
          )}
          <div className="border border-dark-border-subtle rounded-md p-4 bg-dark-bg-tertiary">
            <div className="flex items-center justify-between mb-3">
              <div className="flex items-center gap-2">
                <span className="text-sm font-medium text-dark-text-secondary">
                  Match
                </span>
                <select
                  value={group.logicOperator}
                  name="groupLogic"
                  onChange={(e) =>
                    updateGroupLogic(group.id, e.target.value as 'AND' | 'OR')
                  }
                  className="text-sm h-8 rounded-md border border-dark-border-subtle bg-dark-bg-secondary text-dark-text-primary px-2 focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                >
                  <option value="AND">ALL of the following</option>
                  <option value="OR">ANY of the following</option>
                </select>
              </div>
              {groups.length > 1 && (
                <button
                  type="button"
                  onClick={() => removeGroup(group.id)}
                  className="text-dark-text-muted hover:text-accent-red transition-colors p-1 rounded hover:bg-accent-red/10"
                >
                  <TrashIcon className="h-4 w-4" />
                </button>
              )}
            </div>

            <div className="space-y-2">
              {group.conditions.map((condition, condIndex) => (
                <ConditionRow
                  key={condition.id}
                  condition={condition}
                  showLogic={condIndex > 0}
                  logicOperator={group.logicOperator}
                  canDelete={group.conditions.length > 1}
                  segments={segments}
                  onUpdate={(updates) =>
                    updateCondition(group.id, condition.id, updates)
                  }
                  onDelete={() => removeCondition(group.id, condition.id)}
                />
              ))}
            </div>

            <button
              type="button"
              onClick={() => addCondition(group.id)}
              data-testid="add-condition-button"
              className="mt-3 inline-flex items-center text-sm text-accent-blue hover:text-accent-blue-hover transition-colors"
            >
              <PlusIcon className="h-4 w-4 mr-1" />
              Add condition
            </button>
          </div>
        </div>
      ))}

      <button
        type="button"
        onClick={addGroup}
        className="inline-flex items-center text-sm text-dark-text-muted hover:text-dark-text-secondary border border-dashed border-dark-border-subtle rounded-md px-4 py-2 w-full justify-center hover:border-dark-border-medium transition-colors bg-dark-bg-secondary/50"
      >
        <PlusIcon className="h-4 w-4 mr-1" />
        Add condition group
      </button>
    </div>
  );
}

interface ConditionRowProps {
  condition: Condition;
  showLogic: boolean;
  logicOperator: 'AND' | 'OR';
  canDelete: boolean;
  segments?: Segment[];
  onUpdate: (updates: Partial<Condition>) => void;
  onDelete: () => void;
}

function ConditionRow({
  condition,
  showLogic,
  logicOperator,
  canDelete,
  segments,
  onUpdate,
  onDelete,
}: ConditionRowProps) {
  const attrType = getAttributeType(condition.attribute);
  const operators = OPERATORS[attrType as keyof typeof OPERATORS] || OPERATORS.custom;

  const selectClasses = "text-sm h-8 rounded-md border border-dark-border-subtle bg-dark-bg-secondary text-dark-text-primary px-2 focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus";
  const inputClasses = "text-sm h-8 rounded-md border border-dark-border-subtle bg-dark-bg-secondary text-dark-text-primary px-2 focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus placeholder:text-dark-text-muted";

  return (
    <div className="flex items-center gap-2 bg-dark-bg-secondary p-2 rounded-md border border-dark-border-subtle">
      {showLogic && (
        <span className="text-xs font-medium text-dark-text-muted w-8 text-center">
          {logicOperator}
        </span>
      )}
      {!showLogic && <span className="w-8" />}

      {/* Attribute selector */}
      <select
        value={condition.attribute}
        name="attribute"
        onChange={(e) => onUpdate({ attribute: e.target.value })}
        className={clsx(selectClasses, 'flex-1 min-w-0')}
      >
        {COMMON_ATTRIBUTES.map((attr) => (
          <option key={attr.value} value={attr.value}>
            {attr.label}
          </option>
        ))}
      </select>

      {/* Custom attribute input */}
      {condition.attribute === 'custom' && (
        <input
          type="text"
          placeholder="attribute.path"
          value={condition.customAttribute || ''}
          onChange={(e) => onUpdate({ customAttribute: e.target.value })}
          className={clsx(inputClasses, 'w-32')}
        />
      )}

      {/* Operator selector */}
      <select
        value={condition.operator}
        name="operator"
        onChange={(e) => onUpdate({ operator: e.target.value })}
        className={selectClasses}
      >
        {operators.map((op) => (
          <option key={op.value} value={op.value}>
            {op.label}
          </option>
        ))}
      </select>

      {/* Value input */}
      {condition.attribute === 'segment' ? (
        <select
          value={condition.value}
          onChange={(e) => onUpdate({ value: e.target.value })}
          className={clsx(selectClasses, 'flex-1 min-w-0')}
        >
          {segments && segments.length > 0 ? (
            segments.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))
          ) : (
            <option value="">No segments available</option>
          )}
        </select>
      ) : condition.operator === 'in' ? (
        <input
          type="text"
          placeholder="value1, value2, value3"
          value={condition.value}
          onChange={(e) => onUpdate({ value: e.target.value })}
          className={clsx(inputClasses, 'flex-1 min-w-0')}
        />
      ) : attrType === 'number' ? (
        <input
          type="number"
          value={condition.value}
          onChange={(e) => onUpdate({ value: e.target.value, valueType: 'number' })}
          className={clsx(inputClasses, 'w-24')}
        />
      ) : (
        <input
          type="text"
          placeholder="value"
          value={condition.value}
          onChange={(e) => onUpdate({ value: e.target.value })}
          className={clsx(inputClasses, 'flex-1 min-w-0')}
        />
      )}

      {/* Delete button */}
      {canDelete && (
        <button
          type="button"
          onClick={onDelete}
          className="text-dark-text-muted hover:text-accent-red p-1 rounded hover:bg-accent-red/10 transition-colors"
        >
          <TrashIcon className="h-4 w-4" />
        </button>
      )}
    </div>
  );
}
