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

export interface Condition {
  id: string;
  attribute: string;
  customAttribute?: string;
  operator: string;
  value: string;
  valueType: 'string' | 'number' | 'boolean' | 'list' | 'segment';
}

export interface ConditionGroup {
  id: string;
  logicOperator: 'AND' | 'OR';
  conditions: Condition[];
}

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

// Convert groups to CEL expression and extract segment IDs
function groupsToCEL(groups: ConditionGroup[]): { cel: string; segmentIds: string[] } {
  if (groups.length === 0) return { cel: '', segmentIds: [] };

  const allSegmentIds: string[] = [];

  const groupExpressions = groups.map((group) => {
    if (group.conditions.length === 0) return '';

    const conditionExpressions = group.conditions.map((cond) => {
      if (cond.attribute === 'segment') {
        if (cond.value) {
          allSegmentIds.push(cond.value);
        }
        // Segment membership is handled via segmentIds array in our backend, 
        // for evaluation it's often a separate check, but we can emit a placeholder 
        // if we want CEL to be complete. Currently evaluator.go checks segmentIds first.
        return '';
      }

      const attr = cond.attribute === 'custom' ? cond.customAttribute : cond.attribute;
      if (!attr) return '';

      const isNumeric = cond.valueType === 'number';
      const isBoolean = cond.valueType === 'boolean';
      const isList = cond.valueType === 'list' || cond.operator === 'in';

      let value: string;
      // ... (rest should match)
      if (isList) {
        // Parse comma-separated values
        const values = cond.value.split(',').map((v) => v.trim());
        if (isNumeric) {
          value = `[${values.join(', ')}]`;
        } else {
          value = `[${values.map((v) => `"${v}"`).join(', ')}]`;
        }
      } else if (isNumeric) {
        value = cond.value;
      } else if (isBoolean) {
        value = cond.value.toLowerCase() === 'true' ? 'true' : 'false';
      } else {
        value = `"${cond.value}"`;
      }

      // Generate CEL expression based on operator
      switch (cond.operator) {
        case 'contains':
          return `${attr}.contains(${value})`;
        case 'startsWith':
          return `${attr}.startsWith(${value})`;
        case 'endsWith':
          return `${attr}.endsWith(${value})`;
        case 'in':
          return `${attr} in ${value}`;
        default:
          return `${attr} ${cond.operator} ${value}`;
      }
    });

    const validExpressions = conditionExpressions.filter(Boolean);
    if (validExpressions.length === 0) return '';
    if (validExpressions.length === 1) return validExpressions[0];
    return `(${validExpressions.join(` ${group.logicOperator} `)})`;
  });

  const validGroups = groupExpressions.filter(Boolean);
  const cel = validGroups.length === 0 ? '' : (validGroups.length === 1 ? validGroups[0] : validGroups.join(' AND '));

  return { cel, segmentIds: Array.from(new Set(allSegmentIds)) };
}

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

  // ... (rest of helper functions)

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
              <span className="px-3 py-1 text-xs font-medium bg-gray-200 text-gray-600 rounded-full">
                AND
              </span>
            </div>
          )}
          <div className="border border-gray-200 rounded-lg p-4 bg-gray-50">
            <div className="flex items-center justify-between mb-3">
              <div className="flex items-center gap-2">
                <span className="text-sm font-medium text-gray-700">
                  Match
                </span>
                <select
                  value={group.logicOperator}
                  onChange={(e) =>
                    updateGroupLogic(group.id, e.target.value as 'AND' | 'OR')
                  }
                  className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
                >
                  <option value="AND">ALL of the following</option>
                  <option value="OR">ANY of the following</option>
                </select>
              </div>
              {groups.length > 1 && (
                <button
                  type="button"
                  onClick={() => removeGroup(group.id)}
                  className="text-gray-400 hover:text-red-500"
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
              className="mt-3 inline-flex items-center text-sm text-primary-600 hover:text-primary-700"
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
        className="inline-flex items-center text-sm text-gray-600 hover:text-gray-800 border border-dashed border-gray-300 rounded-lg px-4 py-2 w-full justify-center hover:border-gray-400"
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

  return (
    <div className="flex items-center gap-2 bg-white p-2 rounded-md border border-gray-200">
      {showLogic && (
        <span className="text-xs font-medium text-gray-500 w-8">
          {logicOperator}
        </span>
      )}
      {!showLogic && <span className="w-8" />}

      {/* Attribute selector */}
      <select
        value={condition.attribute}
        onChange={(e) => onUpdate({ attribute: e.target.value })}
        className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 flex-1 min-w-0"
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
          className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 w-32"
        />
      )}

      {/* Operator selector */}
      <select
        value={condition.operator}
        onChange={(e) => onUpdate({ operator: e.target.value })}
        className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500"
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
          className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 flex-1 min-w-0"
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
          className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 flex-1 min-w-0"
        />
      ) : attrType === 'number' ? (
        <input
          type="number"
          value={condition.value}
          onChange={(e) => onUpdate({ value: e.target.value, valueType: 'number' })}
          className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 w-24"
        />
      ) : (
        <input
          type="text"
          placeholder="value"
          value={condition.value}
          onChange={(e) => onUpdate({ value: e.target.value })}
          className="text-sm border-gray-300 rounded-md focus:ring-primary-500 focus:border-primary-500 flex-1 min-w-0"
        />
      )}

      {/* Delete button */}
      {canDelete && (
        <button
          type="button"
          onClick={onDelete}
          className="text-gray-400 hover:text-red-500 p-1"
        >
          <TrashIcon className="h-4 w-4" />
        </button>
      )}
    </div>
  );
}
