import { useEffect, useState, useCallback } from 'react';
import { useParams, Link } from 'react-router-dom';
import { ArrowLeftIcon, PlusIcon, TrashIcon, CodeBracketIcon, Squares2X2Icon, ClockIcon, CalendarIcon, XMarkIcon, BeakerIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { flags, rules, auditLogs, scheduledChanges, flagRollout, segments } from '../services/api';
import type { FlagWithEnv, Rule, AuditLog, ScheduledChange, ScheduledChangeType, Segment } from '../types';
import { clsx } from 'clsx';
import ConditionBuilder from '../components/ConditionBuilder';
import type { ConditionGroup } from '../utils/cel';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button, buttonVariants } from '../components/ui/Button';
import { Toggle } from '../components/ui/Toggle';
import { Input } from '../components/ui/Input';
import { twMerge } from 'tailwind-merge';
import { useProject } from '../contexts/ProjectContext';
import DraggableRuleList from '../components/DraggableRuleList';
import ChangelogSidebar from '../components/ChangelogSidebar';
import { usePendingChanges, useUnsavedChangesWarning } from '../hooks/usePendingChanges';

function cn(...inputs: any[]) {
  return twMerge(clsx(inputs));
}

export default function FlagDetail() {
  const { id } = useParams<{ id: string }>();
  const { environments: envList, selectedEnvironment, selectEnvironment, loading: contextLoading } = useProject();
  const selectedEnv = selectedEnvironment?.id || null;

  const [flag, setFlag] = useState<FlagWithEnv | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showRuleModal, setShowRuleModal] = useState(false);
  const [editingRule, setEditingRule] = useState<Rule | null>(null);

  const [activityLogs, setActivityLogs] = useState<AuditLog[]>([]);
  const [schedules, setSchedules] = useState<ScheduledChange[]>([]);
  const [showScheduleModal, setShowScheduleModal] = useState(false);
  const [rolloutValue, setRolloutValue] = useState<number>(100);
  const [rolloutSaving, setRolloutSaving] = useState(false);
  const [projectSegments, setProjectSegments] = useState<Segment[]>([]);
  const [isUpdating, setIsUpdating] = useState(false);

  // Pending changes system
  const {
    changes,
    addChange,
    clearAllChanges,
    hasChanges,
    changeCount: _changeCount,
    getChangeForEntity,
  } = usePendingChanges(id || null);

  // Track original rules for reverting
  const [originalRules, setOriginalRules] = useState<Rule[]>([]);

  // Warn on page leave with unsaved changes
  useUnsavedChangesWarning(hasChanges);

  useEffect(() => {
    if (!id || !selectedEnv) return;

    const loadFlagWithEnv = async () => {
      try {
        const data = await flags.getWithEnv(id, selectedEnv);
        setFlag(data);
        setOriginalRules(data.rules || []);
        setRolloutValue(data.rolloutPercentage ?? 100);
      } catch (err) {
        console.error('Failed to load flag with env:', err);
        setError(err instanceof Error ? err.message : 'Failed to load flag');
      } finally {
        setLoading(false);
      }
    };

    loadFlagWithEnv();
  }, [id, selectedEnv]);

  useEffect(() => {
    if (!id) return;

    const loadExtras = async () => {
      try {
        const [logs, scheds] = await Promise.all([
          auditLogs.listByFlag(id, 10),
          scheduledChanges.list(id, 10),
        ]);
        setActivityLogs(logs || []);
        setSchedules(scheds || []);

        if (flag?.projectId) {
          const segs = await segments.list(flag.projectId);
          setProjectSegments(segs || []);
        }
      } catch (err) {
        console.error('Failed to load extras:', err);
      }
    };

    loadExtras();
  }, [id, flag?.projectId]);

  const handleToggle = async (checked: boolean) => {
    if (!flag || !selectedEnv) return;
    try {
      const newEnabled = checked;
      setFlag({ ...flag, enabled: newEnabled });
      await flags.toggle(flag.id, selectedEnv, newEnabled);
      toast.success(`Flag ${newEnabled ? 'enabled' : 'disabled'}`);
    } catch (err) {
      setFlag({ ...flag, enabled: !checked });
      toast.error('Failed to toggle flag');
    }
  };

  const handleRulesReorder = (newRules: Rule[]) => {
    if (!flag) return;
    setFlag({ ...flag, rules: newRules });

    // Track reorder as a pending change - store full rules for better diff display
    addChange({
      type: 'reordered',
      entityType: 'rule',
      entityId: 'rules-order',
      entityName: 'Targeting Rules Order',
      originalValue: originalRules.map(r => ({ id: r.id, name: r.name || r.condition?.slice(0, 30) || 'Rule' })),
      newValue: newRules.map(r => ({ id: r.id, name: r.name || r.condition?.slice(0, 30) || 'Rule' })),
    });
  };

  const handleRuleEdit = (rule: Rule) => {
    setEditingRule(rule);
  };

  const handleRuleDelete = (rule: Rule) => {
    if (!flag) return;

    // Track deletion as pending change
    addChange({
      type: 'removed',
      entityType: 'rule',
      entityId: rule.id,
      entityName: rule.name || `Rule ${(flag.rules?.findIndex(r => r.id === rule.id) || 0) + 1}`,
      originalValue: rule,
    });

    // Remove from local state
    setFlag({
      ...flag,
      rules: (flag.rules || []).filter((r) => r.id !== rule.id),
    });
  };

  const handleRuleDuplicate = (rule: Rule) => {
    if (!flag) return;

    // Create a duplicate with a new temporary ID
    const newRule: Rule = {
      ...rule,
      id: `temp-${Date.now()}`,
      name: rule.name ? `${rule.name} (Copy)` : 'Copy',
      priority: (flag.rules?.length || 0) + 1,
    };

    // Track as new rule
    addChange({
      type: 'added',
      entityType: 'rule',
      entityId: newRule.id,
      entityName: newRule.name || 'New Rule',
      newValue: newRule,
    });

    // Add to local state
    setFlag({
      ...flag,
      rules: [...(flag.rules || []), newRule],
    });
  };

  const handleRuleUpdated = (updatedRule: Rule) => {
    if (!flag) return;

    const originalRule = originalRules.find(r => r.id === updatedRule.id);

    // Track update as pending change
    addChange({
      type: 'modified',
      entityType: 'rule',
      entityId: updatedRule.id,
      entityName: updatedRule.name || `Rule`,
      originalValue: originalRule,
      newValue: updatedRule,
    });

    setFlag({
      ...flag,
      rules: (flag.rules || []).map((r) => (r.id === updatedRule.id ? updatedRule : r)),
    });
    setEditingRule(null);
  };

  const handleRolloutSave = async () => {
    if (!flag || !selectedEnv) return;
    setRolloutSaving(true);
    try {
      await flagRollout.set(flag.id, selectedEnv, rolloutValue === 100 ? null : rolloutValue);
      setFlag({ ...flag, rolloutPercentage: rolloutValue === 100 ? undefined : rolloutValue });
      toast.success('Rollout percentage saved');
    } catch (err) {
      toast.error('Failed to save rollout percentage');
    } finally {
      setRolloutSaving(false);
    }
  };

  const handleUpdateFlag = async (data: Partial<{ name: string; description: string; defaultValue: unknown }>) => {
    if (!flag) return;
    setIsUpdating(true);
    try {
      const updated = await flags.update(flag.id, data);
      setFlag({ ...flag, ...updated });
      toast.success('Flag updated');
    } catch (err) {
      toast.error('Failed to update flag');
    } finally {
      setIsUpdating(false);
    }
  };

  const parseValue = (value: string, type: string): unknown => {
    switch (type) {
      case 'boolean':
        return value === 'true';
      case 'number':
        return parseFloat(value);
      case 'json':
        try {
          return JSON.parse(value);
        } catch {
          return value;
        }
      default:
        return value;
    }
  };

  const handleCancelSchedule = async (scheduleId: string) => {
    if (!flag) return;
    try {
      await scheduledChanges.cancel(flag.id, scheduleId);
      setSchedules(schedules.filter(s => s.id !== scheduleId));
      toast.success('Scheduled change cancelled');
    } catch (err) {
      toast.error('Failed to cancel scheduled change');
    }
  };

  const handleApplyChanges = async () => {
    if (!flag || !selectedEnv) return;

    try {
      // Apply all pending changes
      for (const change of changes) {
        if (change.type === 'removed' && change.entityType === 'rule') {
          await rules.delete(change.entityId);
        } else if (change.type === 'modified' && change.entityType === 'rule') {
          const updatedRule = change.newValue as Rule;
          await rules.update(change.entityId, {
            name: updatedRule.name,
            condition: updatedRule.condition,
            serveValue: updatedRule.serveValue,
            segmentIds: updatedRule.segmentIds,
          });
        } else if (change.type === 'reordered' && change.entityId === 'rules-order') {
          const newOrderItems = change.newValue as Array<{ id: string; name: string }>;
          const newOrder = newOrderItems.map(item => item.id);
          await rules.reorder(flag.id, selectedEnv, newOrder);
        } else if (change.type === 'added' && change.entityType === 'rule') {
          // New rules should have been created via the modal already
        }
      }

      // Update original rules to current state
      setOriginalRules(flag.rules || []);
      clearAllChanges();
      toast.success('All changes applied successfully');
    } catch (err) {
      toast.error('Failed to apply some changes');
    }
  };

  const handleDiscardChanges = () => {
    if (!flag) return;

    // Revert to original rules
    setFlag({ ...flag, rules: originalRules });
    clearAllChanges();
    toast.success('Changes discarded');
  };

  const handleRevertChange = (changeId: string) => {
    const change = changes.find(c => c.id === changeId);
    if (!change || !flag) return;

    if (change.type === 'removed') {
      // Re-add the removed rule
      const rule = change.originalValue as Rule;
      setFlag({
        ...flag,
        rules: [...(flag.rules || []), rule],
      });
    } else if (change.type === 'modified') {
      // Revert to original value
      const originalRule = change.originalValue as Rule;
      setFlag({
        ...flag,
        rules: (flag.rules || []).map(r => r.id === change.entityId ? originalRule : r),
      });
    } else if (change.type === 'reordered') {
      // Revert to original order
      const originalOrderItems = change.originalValue as Array<{ id: string; name: string }>;
      const rulesMap = new Map((flag.rules || []).map(r => [r.id, r]));
      const reorderedRules = originalOrderItems.map(item => rulesMap.get(item.id)).filter(Boolean) as Rule[];
      setFlag({ ...flag, rules: reorderedRules });
    }
  };

  if (loading || contextLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-accent-blue" />
      </div>
    );
  }

  if (error || !flag) {
    return (
      <div className="text-center py-12">
        <h3 className="text-lg font-medium text-accent-red">{error || 'Flag not found'}</h3>
        <Link to="/flags" className={cn(buttonVariants.ghost, "mt-4 text-dark-text-secondary")}>
          Back to flags
        </Link>
      </div>
    );
  }

  const flagRules = flag.rules || [];

  return (
    <div className={cn("transition-all duration-300", hasChanges && "pr-80")}>
      {/* Main Content */}
      <div className="space-y-6">
        {/* Deleted Banner */}
        {flag.deletedAt && (
          <div className="bg-accent-red/10 border-l-4 border-accent-red p-4 rounded-r-md">
            <div className="flex">
              <div className="flex-shrink-0">
                <TrashIcon className="h-5 w-5 text-accent-red" aria-hidden="true" />
              </div>
              <div className="ml-3">
                <p className="text-sm text-accent-red">
                  This flag was deleted on {new Date(flag.deletedAt).toLocaleDateString()}.
                  Review the configuration below, or restore it to make changes.
                </p>
              </div>
              <div className="ml-auto pl-3">
                <Button
                  variant="danger"
                  size="sm"
                  onClick={async () => {
                    if (window.confirm('Are you sure you want to restore this flag?')) {
                      try {
                        await flags.restore(flag.id);
                        toast.success('Flag restored');
                        window.location.reload();
                      } catch (err) {
                        toast.error(err instanceof Error ? err.message : 'Failed to restore flag');
                      }
                    }
                  }}
                >
                  Restore Flag
                </Button>
              </div>
            </div>
          </div>
        )}

        {/* Header */}
        <div className="flex flex-col gap-4">
          <Link
            to="/flags"
            className="inline-flex items-center text-sm text-dark-text-muted hover:text-dark-text-secondary w-fit transition-colors"
          >
            <ArrowLeftIcon className="h-4 w-4 mr-1" />
            Back to flags
          </Link>
          <div className="flex items-start justify-between">
            <div>
              <h1 className="text-2xl font-bold text-dark-text-primary font-mono">{flag.name}</h1>
              <Badge variant="neutral" className="mt-2 font-mono text-xs">{flag.key}</Badge>
              {flag.description && (
                <p className="mt-2 text-dark-text-secondary max-w-2xl">{flag.description}</p>
              )}
            </div>
            <div className="flex items-center gap-4">
              <div className="flex items-center gap-4 bg-dark-bg-secondary p-3 rounded-md border border-dark-border-subtle">
                <span className="text-sm font-medium text-dark-text-secondary mr-2">Status</span>
                <Toggle checked={flag.enabled} onChange={handleToggle} disabled={!!flag.deletedAt} />
              </div>
              {selectedEnv && !flag.deletedAt && (
                <Button as={Link} to={`/playground?flag=${flag.id}`} variant="secondary">
                  <BeakerIcon className="h-4 w-4 mr-2" />
                  Open in Playground
                </Button>
              )}
            </div>
          </div>
        </div>

        {/* Environment tabs */}
        {envList.length > 0 && (
          <div className="border-b border-dark-border-subtle">
            <nav className="-mb-px flex space-x-6">
              {envList.map((env) => (
                <button
                  key={env.id}
                  onClick={() => selectEnvironment(env.id)}
                  className={clsx(
                    selectedEnv === env.id
                      ? 'border-accent-blue text-accent-blue'
                      : 'border-transparent text-dark-text-muted hover:border-dark-border-medium hover:text-dark-text-secondary',
                    'whitespace-nowrap border-b-2 py-3 px-1 text-sm font-medium flex items-center gap-2 transition-colors'
                  )}
                >
                  <span
                    className="inline-block w-2 h-2 rounded-full"
                    style={{ backgroundColor: env.color }}
                  />
                  {env.name}
                </button>
              ))}
            </nav>
          </div>
        )}

        {/* General Settings */}
        <Card className={flag.deletedAt ? 'opacity-75 pointer-events-none' : ''}>
          <div className="px-6 py-4 border-b border-dark-border-subtle flex items-center justify-between">
            <h2 className="text-lg font-bold text-dark-text-primary font-mono">General Settings</h2>
          </div>
          <div className="p-6 space-y-6">
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              <div className="space-y-4">
                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Name
                  </label>
                  <input
                    type="text"
                    name="name"
                    defaultValue={flag.name}
                    onBlur={(e) => {
                      if (e.target.value !== flag.name) {
                        handleUpdateFlag({ name: e.target.value });
                      }
                    }}
                    disabled={!!flag.deletedAt}
                    className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus disabled:opacity-50"
                  />
                </div>
                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Description
                  </label>
                  <textarea
                    name="description"
                    defaultValue={flag.description}
                    onBlur={(e) => {
                      if (e.target.value !== flag.description) {
                        handleUpdateFlag({ description: e.target.value });
                      }
                    }}
                    disabled={!!flag.deletedAt}
                    rows={2}
                    className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus disabled:opacity-50"
                  />
                </div>
              </div>

              <div className="space-y-4">
                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Flag Type
                  </label>
                  <Badge variant="neutral" className="px-3 py-1 text-sm font-mono uppercase">{flag.type}</Badge>
                  <p className="mt-1 text-xs text-dark-text-muted">Flag type cannot be changed after creation.</p>
                </div>
                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Default Value
                  </label>
                  <div className="flex flex-col gap-2">
                    {flag.type === 'boolean' ? (
                      <select
                        name="defaultValue"
                        value={String(flag.defaultValue)}
                        onChange={(e) => handleUpdateFlag({ defaultValue: parseValue(e.target.value, flag.type) })}
                        disabled={isUpdating || !!flag.deletedAt}
                        className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus disabled:opacity-50"
                      >
                        <option value="true">True</option>
                        <option value="false">False</option>
                      </select>
                    ) : flag.type === 'json' ? (
                      <textarea
                        name="defaultValue"
                        defaultValue={JSON.stringify(flag.defaultValue, null, 2)}
                        onBlur={(e) => {
                          try {
                            const val = JSON.parse(e.target.value);
                            if (JSON.stringify(val) !== JSON.stringify(flag.defaultValue)) {
                              handleUpdateFlag({ defaultValue: val });
                            }
                          } catch (err) {
                            toast.error('Invalid JSON');
                          }
                        }}
                        disabled={!!flag.deletedAt}
                        rows={4}
                        className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary font-mono focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus disabled:opacity-50"
                      />
                    ) : (
                      <input
                        type={flag.type === 'number' ? 'number' : 'text'}
                        name="defaultValue"
                        defaultValue={String(flag.defaultValue)}
                        onBlur={(e) => {
                          const val = parseValue(e.target.value, flag.type);
                          if (val !== flag.defaultValue) {
                            handleUpdateFlag({ defaultValue: val });
                          }
                        }}
                        disabled={!!flag.deletedAt}
                        className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus disabled:opacity-50"
                      />
                    )}
                    <p className="text-xs text-dark-text-muted">Value served when no targeting rules match.</p>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </Card>

        {/* Targeting Rules with DnD */}
        <Card className={flag.deletedAt ? 'opacity-75 pointer-events-none' : ''}>
          <div className="px-6 py-4 border-b border-dark-border-subtle flex items-center justify-between">
            <div>
              <h2 className="text-lg font-bold text-dark-text-primary font-mono">Targeting Rules</h2>
              <p className="text-xs text-dark-text-muted mt-0.5">Drag to reorder. Changes are staged until you apply them.</p>
            </div>
            <Button
              size="sm"
              onClick={() => setShowRuleModal(true)}
              disabled={!!flag.deletedAt}
            >
              <PlusIcon className="-ml-0.5 mr-1.5 h-4 w-4" />
              Add Rule
            </Button>
          </div>
          <div className="p-6">
            {flagRules.length === 0 ? (
              <div className="text-center py-8">
                <p className="text-dark-text-secondary font-medium">No targeting rules configured</p>
                <p className="text-sm text-dark-text-muted mt-1">
                  All users will receive the <strong>Flag Default</strong> value.
                </p>
                <Button
                  variant="secondary"
                  size="sm"
                  className="mt-4"
                  onClick={() => setShowRuleModal(true)}
                  disabled={!!flag.deletedAt}
                >
                  <PlusIcon className="h-4 w-4 mr-1" />
                  Add First Rule
                </Button>
              </div>
            ) : (
              <DraggableRuleList
                rules={flagRules}
                onReorder={handleRulesReorder}
                onEdit={handleRuleEdit}
                onDuplicate={handleRuleDuplicate}
                onDelete={handleRuleDelete}
                getChangeForRule={getChangeForEntity}
              />
            )}
          </div>
        </Card>

        {/* Rollout Percentage */}
        <Card className={flag.deletedAt ? 'opacity-75 pointer-events-none' : ''}>
          <div className="px-6 py-4 border-b border-dark-border-subtle">
            <h2 className="text-lg font-bold text-dark-text-primary font-mono">Rollout Percentage</h2>
            <p className="text-xs text-dark-text-muted mt-0.5">
              Control what percentage of users receive this flag. This applies before any targeting rules.
            </p>
          </div>
          <div className="p-6">
            <div className="flex flex-wrap items-center gap-3">
              {flag.enabled ? (
                <>
                  <input
                    type="range"
                    min="0"
                    max="100"
                    value={rolloutValue}
                    onChange={(e) => setRolloutValue(parseInt(e.target.value))}
                    disabled={!!flag.deletedAt}
                    className="flex-1 h-2 bg-dark-bg-tertiary rounded-lg appearance-none cursor-pointer accent-accent-blue"
                  />
                  <div className="flex items-center gap-2">
                    <input
                      type="number"
                      min="0"
                      max="100"
                      value={rolloutValue}
                      onChange={(e) => setRolloutValue(Math.min(100, Math.max(0, parseInt(e.target.value) || 0)))}
                      disabled={!!flag.deletedAt}
                      className="w-16 h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary text-sm text-center text-dark-text-primary focus:outline-none focus:border-dark-border-focus"
                    />
                    <span className="text-sm text-dark-text-muted">%</span>
                  </div>
                  <Button
                    size="sm"
                    onClick={handleRolloutSave}
                    disabled={rolloutSaving || rolloutValue === (flag?.rolloutPercentage ?? 100) || !!flag.deletedAt}
                  >
                    {rolloutSaving ? 'Saving...' : 'Save'}
                  </Button>
                </>
              ) : (
                <p className="text-sm text-dark-text-muted">Flag is disabled, rollout percentage is not applicable.</p>
              )}
            </div>
            {rolloutValue < 100 && (
              <p className="mt-3 text-sm text-accent-amber">
                Only {rolloutValue}% of users will be eligible for this flag. The rest will receive the default value.
              </p>
            )}
          </div>
        </Card>

        {/* Scheduled Changes */}
        <Card className={flag.deletedAt ? 'opacity-75 pointer-events-none' : ''}>
          <div className="px-6 py-4 border-b border-dark-border-subtle flex items-center justify-between">
            <div>
              <h2 className="text-lg font-bold text-dark-text-primary font-mono">Scheduled Changes</h2>
              <p className="text-xs text-dark-text-muted mt-0.5">
                Schedule flag changes to happen automatically at a specific time.
              </p>
            </div>
            <Button
              size="sm"
              onClick={() => setShowScheduleModal(true)}
              disabled={!!flag.deletedAt}
            >
              <CalendarIcon className="-ml-0.5 mr-1.5 h-4 w-4" />
              Schedule Change
            </Button>
          </div>
          <div className="p-6">
            {schedules.filter(s => s.status === 'pending').length === 0 ? (
              <p className="text-dark-text-muted text-sm text-center py-4">No pending scheduled changes.</p>
            ) : (
              <div className="space-y-3">
                {schedules.filter(s => s.status === 'pending').map((schedule) => (
                  <div
                    key={schedule.id}
                    className="flex items-center justify-between p-3 bg-accent-amber/10 rounded-md border border-accent-amber/20"
                  >
                    <div className="flex items-center gap-3">
                      <ClockIcon className="h-5 w-5 text-accent-amber" />
                      <div>
                        <p className="text-sm font-medium text-dark-text-primary">
                          {schedule.changeType === 'enable' && 'Enable flag'}
                          {schedule.changeType === 'disable' && 'Disable flag'}
                          {schedule.changeType === 'rollout' && `Set rollout to ${schedule.changeValue?.percentage}%`}
                        </p>
                        <p className="text-xs text-dark-text-muted">
                          Scheduled for {new Date(schedule.scheduledAt).toLocaleString()}
                        </p>
                      </div>
                    </div>
                    <Button
                      size="sm"
                      variant="ghost"
                      className="text-accent-red hover:bg-accent-red/10"
                      onClick={() => handleCancelSchedule(schedule.id)}
                      disabled={!!flag.deletedAt}
                    >
                      <XMarkIcon className="h-4 w-4" />
                    </Button>
                  </div>
                ))}
              </div>
            )}
          </div>
        </Card>

        {/* Activity Feed */}
        <Card>
          <div className="px-6 py-4 border-b border-dark-border-subtle">
            <h2 className="text-lg font-bold text-dark-text-primary font-mono">Recent Activity</h2>
          </div>
          <div className="p-6">
            {activityLogs.length === 0 ? (
              <p className="text-dark-text-muted text-sm text-center py-4">No activity recorded yet.</p>
            ) : (
              <div className="space-y-4">
                {activityLogs.map((log) => (
                  <AuditLogItem key={log.id} log={log} />
                ))}
              </div>
            )}
          </div>
        </Card>

        {/* Danger Zone */}
        {!flag.deletedAt && (
          <Card className="border-accent-red/30 bg-accent-red/5">
            <div className="px-6 py-4 border-b border-accent-red/20">
              <h2 className="text-lg font-bold text-accent-red font-mono">Danger Zone</h2>
            </div>
            <div className="p-6">
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm font-medium text-dark-text-primary">Delete this flag</p>
                  <p className="text-sm text-dark-text-muted mt-1">
                    Once deleted, it can be recovered within 30 days. After that, it is permanently removed.
                  </p>
                </div>
                <Button
                  variant="danger"
                  onClick={async () => {
                    if (window.confirm('Are you sure you want to delete this flag?')) {
                      try {
                        await flags.delete(flag.id);
                        toast.success('Flag deleted');
                        window.location.href = '/flags';
                      } catch (err) {
                        toast.error('Failed to delete flag');
                      }
                    }
                  }}
                >
                  Delete Flag
                </Button>
              </div>
            </div>
          </Card>
        )}

        {/* Modals */}
        {showRuleModal && selectedEnv && (
          <AddRuleModal
            flag={flag}
            envId={selectedEnv}
            availableSegments={projectSegments}
            onClose={() => setShowRuleModal(false)}
            onCreated={(rule) => {
              // Track as pending addition
              addChange({
                type: 'added',
                entityType: 'rule',
                entityId: rule.id,
                entityName: rule.name || 'New Rule',
                newValue: rule,
              });

              setFlag({ ...flag, rules: [...flagRules, rule] });
              setShowRuleModal(false);
              toast.success('Rule created');
            }}
          />
        )}

        {editingRule && selectedEnv && (
          <EditRuleModal
            flag={flag}
            rule={editingRule}
            availableSegments={projectSegments}
            onClose={() => setEditingRule(null)}
            onUpdated={handleRuleUpdated}
          />
        )}

        {showScheduleModal && selectedEnv && (
          <ScheduleModal
            flagId={flag.id}
            envId={selectedEnv}
            onClose={() => setShowScheduleModal(false)}
            onCreated={(schedule) => {
              setSchedules([schedule, ...schedules]);
              setShowScheduleModal(false);
              toast.success('Change scheduled');
            }}
          />
        )}
      </div>

      {/* Changelog Sidebar */}
      <ChangelogSidebar
        changes={changes}
        onApplyAll={handleApplyChanges}
        onDiscardAll={handleDiscardChanges}
        onRevert={handleRevertChange}
      />
    </div>
  );
}

function AddRuleModal({
  flag,
  envId,
  availableSegments,
  onClose,
  onCreated,
}: {
  flag: FlagWithEnv;
  envId: string;
  availableSegments: Segment[];
  onClose: () => void;
  onCreated: (rule: Rule) => void;
}) {
  const [name, setName] = useState('');
  const [condition, setCondition] = useState('');
  const [conditionGroups, setConditionGroups] = useState<ConditionGroup[]>([]);
  const [segmentIds, setSegmentIds] = useState<string[]>([]);
  const [serveValue, setServeValue] = useState(flag.type === 'boolean' ? 'false' : '');
  const [loading, setLoading] = useState(false);
  const [mode, setMode] = useState<'visual' | 'advanced'>('visual');
  const [validationResult, setValidationResult] = useState<{
    valid: boolean;
    error?: string;
  } | null>(null);

  const parseServeValue = (value: string, type: string): unknown => {
    switch (type) {
      case 'boolean':
        return value === 'true';
      case 'number':
        return parseFloat(value);
      case 'json':
        try {
          return JSON.parse(value);
        } catch {
          return value;
        }
      default:
        return value;
    }
  };

  const handleConditionChange = useCallback((celExpression: string, groups: ConditionGroup[], segIds?: string[]) => {
    setCondition(celExpression);
    setConditionGroups(groups);
    setSegmentIds(segIds || []);
    setValidationResult(null);
  }, []);

  useEffect(() => {
    if (mode !== 'advanced' || !condition.trim()) {
      return;
    }

    const timer = setTimeout(() => {
      validateCondition();
    }, 500);

    return () => clearTimeout(timer);
  }, [condition, mode]);

  const validateCondition = async () => {
    if (!condition) {
      setValidationResult(null);
      return;
    }
    try {
      const result = await rules.validate(condition);
      setValidationResult(result);
    } catch {
      setValidationResult({ valid: false, error: 'Failed to validate' });
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!condition.trim() && segmentIds.length === 0) {
      toast.error('Please add at least one condition or segment');
      return;
    }

    setLoading(true);

    try {
      const rule = await rules.create(flag.id, envId, {
        name,
        condition,
        serveValue: parseServeValue(serveValue, flag.type),
        segmentIds,
      });
      onCreated(rule);
    } catch (err) {
      toast.error('Failed to create rule');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-black/80 backdrop-blur-sm" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
          <form onSubmit={handleSubmit}>
            <div className="px-6 py-5">
              <h3 className="text-lg font-bold text-dark-text-primary mb-6 font-mono">
                Add Targeting Rule
              </h3>
              <div className="space-y-4">
                <Input
                  label="Rule Name (optional)"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="e.g., Premium US Users"
                />

                <div>
                  <div className="flex items-center justify-between mb-2">
                    <label className="block text-xs font-medium text-dark-text-secondary">
                      Conditions
                    </label>
                    <div className="flex items-center gap-1 bg-dark-bg-tertiary rounded-md p-0.5 border border-dark-border-subtle">
                      <button
                        type="button"
                        onClick={() => setMode('visual')}
                        className={clsx(
                          'inline-flex items-center px-2.5 py-1 text-xs font-medium rounded transition-colors',
                          mode === 'visual'
                            ? 'bg-dark-bg-secondary text-dark-text-primary'
                            : 'text-dark-text-muted hover:text-dark-text-secondary'
                        )}
                      >
                        <Squares2X2Icon className="h-3.5 w-3.5 mr-1" />
                        Visual
                      </button>
                      <button
                        type="button"
                        onClick={() => setMode('advanced')}
                        className={clsx(
                          'inline-flex items-center px-2.5 py-1 text-xs font-medium rounded transition-colors',
                          mode === 'advanced'
                            ? 'bg-dark-bg-secondary text-dark-text-primary'
                            : 'text-dark-text-muted hover:text-dark-text-secondary'
                        )}
                      >
                        <CodeBracketIcon className="h-3.5 w-3.5 mr-1" />
                        Advanced
                      </button>
                    </div>
                  </div>

                  {mode === 'visual' ? (
                    <div className="mt-2">
                      <ConditionBuilder
                        onChange={handleConditionChange}
                        initialGroups={conditionGroups.length > 0 ? conditionGroups : undefined}
                        segments={availableSegments}
                      />
                      {condition && (
                        <div className="mt-3 p-3 bg-dark-bg-tertiary rounded-md border border-dark-border-subtle">
                          <p className="text-[10px] font-medium text-dark-text-muted uppercase tracking-wider mb-1">Generated expression</p>
                          <code className="text-xs text-accent-blue font-mono break-all">
                            {condition}
                          </code>
                        </div>
                      )}
                    </div>
                  ) : (
                    <div>
                      <textarea
                        name="condition"
                        value={condition}
                        onChange={(e) => {
                          setCondition(e.target.value);
                          setValidationResult(null);
                        }}
                        onBlur={validateCondition}
                        rows={3}
                        placeholder='user.country == "US" AND user.tier == "premium"'
                        className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary font-mono placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      />
                      <p className="mt-1 text-xs text-dark-text-muted">
                        Use CEL (Common Expression Language) syntax
                      </p>
                      {validationResult && (
                        <p
                          className={clsx(
                            'mt-1 text-sm',
                            validationResult.valid ? 'text-accent-green' : 'text-accent-red'
                          )}
                        >
                          {validationResult.valid ? 'Valid expression' : validationResult.error}
                        </p>
                      )}
                    </div>
                  )}
                </div>

                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Serve Value
                  </label>
                  {flag.type === 'boolean' ? (
                    <div className="flex items-center gap-3">
                      <Toggle
                        checked={serveValue === 'true'}
                        onChange={(checked) => setServeValue(checked ? 'true' : 'false')}
                      />
                      <span className="text-sm text-dark-text-secondary">
                        {serveValue === 'true' ? 'True' : 'False'}
                      </span>
                    </div>
                  ) : flag.type === 'number' ? (
                    <input
                      type="number"
                      name="serveValue"
                      value={serveValue}
                      onChange={(e) => setServeValue(e.target.value)}
                      placeholder="Enter number value"
                      className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      required
                    />
                  ) : flag.type === 'json' ? (
                    <textarea
                      value={serveValue}
                      onChange={(e) => setServeValue(e.target.value)}
                      placeholder='{"key": "value"}'
                      rows={3}
                      className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary font-mono placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      required
                    />
                  ) : (
                    <input
                      type="text"
                      value={serveValue}
                      onChange={(e) => setServeValue(e.target.value)}
                      placeholder="Enter value (e.g., welcome-us)"
                      className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      required
                    />
                  )}
                </div>
              </div>
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button
                type="submit"
                disabled={loading || (!condition.trim() && segmentIds.length === 0) || (mode === 'advanced' && validationResult !== null && !validationResult.valid)}
                isLoading={loading}
              >
                Create Rule
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
              >
                Cancel
              </Button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}

function EditRuleModal({
  flag,
  rule,
  availableSegments,
  onClose,
  onUpdated,
}: {
  flag: FlagWithEnv;
  rule: Rule;
  availableSegments: Segment[];
  onClose: () => void;
  onUpdated: (rule: Rule) => void;
}) {
  const [name, setName] = useState(rule.name || '');
  const [condition, setCondition] = useState(rule.condition || '');
  const [conditionGroups, setConditionGroups] = useState<ConditionGroup[]>([]);
  const [segmentIds, setSegmentIds] = useState<string[]>(rule.segmentIds || []);
  const [serveValue, setServeValue] = useState(
    flag.type === 'boolean'
      ? String(rule.serveValue)
      : flag.type === 'json'
        ? JSON.stringify(rule.serveValue, null, 2)
        : String(rule.serveValue ?? '')
  );
  const [saving, _setSaving] = useState(false);
  const [mode, setMode] = useState<'visual' | 'advanced'>('advanced');
  const [validationResult, setValidationResult] = useState<{
    valid: boolean;
    error?: string;
  } | null>(null);

  const parseServeValue = (value: string, type: string): unknown => {
    switch (type) {
      case 'boolean':
        return value === 'true';
      case 'number':
        return parseFloat(value);
      case 'json':
        try {
          return JSON.parse(value);
        } catch {
          return value;
        }
      default:
        return value;
    }
  };

  const handleConditionChange = useCallback((celExpression: string, groups: ConditionGroup[], segIds?: string[]) => {
    setCondition(celExpression);
    setConditionGroups(groups);
    setSegmentIds(segIds || []);
    setValidationResult(null);
  }, []);

  useEffect(() => {
    if (mode !== 'advanced' || !condition.trim()) {
      return;
    }

    const timer = setTimeout(() => {
      validateCondition();
    }, 500);

    return () => clearTimeout(timer);
  }, [condition, mode]);

  const validateCondition = async () => {
    if (!condition) {
      setValidationResult(null);
      return;
    }
    try {
      const result = await rules.validate(condition);
      setValidationResult(result);
    } catch {
      setValidationResult({ valid: false, error: 'Failed to validate' });
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!condition.trim() && segmentIds.length === 0) {
      toast.error('Please add at least one condition or segment');
      return;
    }

    // Update locally - changes will be applied when user clicks Apply
    const updatedRule: Rule = {
      ...rule,
      name,
      condition,
      serveValue: parseServeValue(serveValue, flag.type),
      segmentIds,
    };
    onUpdated(updatedRule);
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-black/80 backdrop-blur-sm" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
          <form onSubmit={handleSubmit}>
            <div className="px-6 py-5">
              <h3 className="text-lg font-bold text-dark-text-primary mb-6 font-mono">
                Edit Targeting Rule
              </h3>
              <div className="space-y-4">
                <Input
                  label="Rule Name (optional)"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="e.g., Premium US Users"
                />

                <div>
                  <div className="flex items-center justify-between mb-2">
                    <label className="block text-xs font-medium text-dark-text-secondary">
                      Conditions
                    </label>
                    <div className="flex items-center gap-1 bg-dark-bg-tertiary rounded-md p-0.5 border border-dark-border-subtle">
                      <button
                        type="button"
                        onClick={() => setMode('visual')}
                        className={clsx(
                          'inline-flex items-center px-2.5 py-1 text-xs font-medium rounded transition-colors',
                          mode === 'visual'
                            ? 'bg-dark-bg-secondary text-dark-text-primary'
                            : 'text-dark-text-muted hover:text-dark-text-secondary'
                        )}
                      >
                        <Squares2X2Icon className="h-3.5 w-3.5 mr-1" />
                        Visual
                      </button>
                      <button
                        type="button"
                        onClick={() => setMode('advanced')}
                        className={clsx(
                          'inline-flex items-center px-2.5 py-1 text-xs font-medium rounded transition-colors',
                          mode === 'advanced'
                            ? 'bg-dark-bg-secondary text-dark-text-primary'
                            : 'text-dark-text-muted hover:text-dark-text-secondary'
                        )}
                      >
                        <CodeBracketIcon className="h-3.5 w-3.5 mr-1" />
                        Advanced
                      </button>
                    </div>
                  </div>

                  {mode === 'visual' ? (
                    <div className="mt-2">
                      <ConditionBuilder
                        onChange={handleConditionChange}
                        initialGroups={conditionGroups.length > 0 ? conditionGroups : undefined}
                        segments={availableSegments}
                      />
                      {condition && (
                        <div className="mt-3 p-3 bg-dark-bg-tertiary rounded-md border border-dark-border-subtle">
                          <p className="text-[10px] font-medium text-dark-text-muted uppercase tracking-wider mb-1">Generated expression</p>
                          <code className="text-xs text-accent-blue font-mono break-all">
                            {condition}
                          </code>
                        </div>
                      )}
                    </div>
                  ) : (
                    <div>
                      <textarea
                        name="condition"
                        value={condition}
                        onChange={(e) => {
                          setCondition(e.target.value);
                          setValidationResult(null);
                        }}
                        onBlur={validateCondition}
                        rows={3}
                        placeholder='user.country == "US" AND user.tier == "premium"'
                        className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary font-mono placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      />
                      <p className="mt-1 text-xs text-dark-text-muted">
                        Use CEL (Common Expression Language) syntax
                      </p>
                      {validationResult && (
                        <p
                          className={clsx(
                            'mt-1 text-sm',
                            validationResult.valid ? 'text-accent-green' : 'text-accent-red'
                          )}
                        >
                          {validationResult.valid ? 'Valid expression' : validationResult.error}
                        </p>
                      )}
                    </div>
                  )}
                </div>

                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Serve Value
                  </label>
                  {flag.type === 'boolean' ? (
                    <div className="flex items-center gap-3">
                      <Toggle
                        checked={serveValue === 'true'}
                        onChange={(checked) => setServeValue(checked ? 'true' : 'false')}
                      />
                      <span className="text-sm text-dark-text-secondary">
                        {serveValue === 'true' ? 'True' : 'False'}
                      </span>
                    </div>
                  ) : flag.type === 'number' ? (
                    <input
                      type="number"
                      name="serveValue"
                      value={serveValue}
                      onChange={(e) => setServeValue(e.target.value)}
                      placeholder="Enter number value"
                      className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      required
                    />
                  ) : flag.type === 'json' ? (
                    <textarea
                      value={serveValue}
                      onChange={(e) => setServeValue(e.target.value)}
                      placeholder='{"key": "value"}'
                      rows={3}
                      className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary font-mono placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      required
                    />
                  ) : (
                    <input
                      type="text"
                      value={serveValue}
                      onChange={(e) => setServeValue(e.target.value)}
                      placeholder="Enter value (e.g., welcome-us)"
                      className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                      required
                    />
                  )}
                </div>
              </div>
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button
                type="submit"
                disabled={saving || (!condition.trim() && segmentIds.length === 0) || (mode === 'advanced' && validationResult !== null && !validationResult.valid)}
                isLoading={saving}
              >
                Save Changes
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
              >
                Cancel
              </Button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}

function ScheduleModal({
  flagId,
  envId,
  onClose,
  onCreated,
}: {
  flagId: string;
  envId: string;
  onClose: () => void;
  onCreated: (schedule: ScheduledChange) => void;
}) {
  const [changeType, setChangeType] = useState<ScheduledChangeType>('enable');
  const [percentage, setPercentage] = useState(50);
  const [scheduledAt, setScheduledAt] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    const date = new Date();
    date.setHours(date.getHours() + 1);
    date.setMinutes(0);
    setScheduledAt(date.toISOString().slice(0, 16));
  }, []);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      const schedule = await scheduledChanges.create(flagId, {
        environmentId: envId,
        changeType,
        changeValue: changeType === 'rollout' ? { percentage } : undefined,
        scheduledAt: new Date(scheduledAt).toISOString(),
      });
      onCreated(schedule);
    } catch (err) {
      toast.error('Failed to schedule change');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-black/80 backdrop-blur-sm" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-md">
          <form onSubmit={handleSubmit}>
            <div className="px-6 py-5">
              <h3 className="text-lg font-bold text-dark-text-primary mb-6 font-mono">
                Schedule Change
              </h3>
              <div className="space-y-4">
                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Change Type
                  </label>
                  <select
                    value={changeType}
                    onChange={(e) => setChangeType(e.target.value as ScheduledChangeType)}
                    className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                  >
                    <option value="enable">Enable Flag</option>
                    <option value="disable">Disable Flag</option>
                    <option value="rollout">Change Rollout Percentage</option>
                  </select>
                </div>

                {changeType === 'rollout' && (
                  <div>
                    <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                      Rollout Percentage
                    </label>
                    <div className="flex items-center gap-2">
                      <input
                        type="range"
                        min="0"
                        max="100"
                        value={percentage}
                        onChange={(e) => setPercentage(parseInt(e.target.value))}
                        className="flex-1 h-2 bg-dark-bg-tertiary rounded-lg appearance-none cursor-pointer accent-accent-blue"
                      />
                      <input
                        type="number"
                        min="0"
                        max="100"
                        value={percentage}
                        onChange={(e) => setPercentage(Math.min(100, Math.max(0, parseInt(e.target.value) || 0)))}
                        className="w-16 h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary text-sm text-center text-dark-text-primary focus:outline-none focus:border-dark-border-focus"
                      />
                      <span className="text-sm text-dark-text-muted">%</span>
                    </div>
                  </div>
                )}

                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Scheduled Time
                  </label>
                  <input
                    type="datetime-local"
                    value={scheduledAt}
                    onChange={(e) => setScheduledAt(e.target.value)}
                    min={new Date().toISOString().slice(0, 16)}
                    required
                    className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                  />
                  <p className="mt-1 text-xs text-dark-text-muted">
                    The change will be applied at this time automatically.
                  </p>
                </div>
              </div>
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button
                type="submit"
                disabled={loading || !scheduledAt}
                isLoading={loading}
              >
                Schedule
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
              >
                Cancel
              </Button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}

function AuditLogItem({ log }: { log: AuditLog }) {
  const getMessage = (log: AuditLog) => {
    switch (log.action) {
      case 'create':
        if (log.entityType === 'rule') return `Created rule "${log.entityName || 'Unnamed Rule'}"`;
        if (log.entityType === 'segment') return `Created segment "${log.entityName}"`;
        return `Created ${log.entityType} "${log.entityName}"`;
      case 'update':
        if (log.entityType === 'rule') return `Updated rule "${log.entityName || 'Unnamed Rule'}"`;
        return `Updated ${log.entityType} "${log.entityName}"`;
      case 'delete':
        if (log.entityType === 'rule') return `Deleted rule "${log.entityName || 'Unnamed Rule'}"`;
        return `Deleted ${log.entityType} "${log.entityName}"`;
      case 'toggle': {
        const enabled = log.changes?.enabled;
        return `${enabled ? 'Enabled' : 'Disabled'} flag`;
      }
      case 'rollout': {
        const percentage = log.changes?.rolloutPercentage;
        return `Set rollout to ${percentage}%`;
      }
      case 'reorder':
        return 'Reordered targeting rules';
      default:
        return `${log.action} ${log.entityType}`;
    }
  };

  const renderChanges = (changes: any) => {
    if (!changes || (typeof changes === 'object' && Object.keys(changes).length === 0)) return null;

    if (log.entityType === 'rule' && Array.isArray(changes)) {
      return (
        <div className="mt-2 space-y-1">
          {changes.map((change: any, i: number) => (
            <div key={i} className="text-xs">
              <span className="font-medium text-dark-text-secondary">{change.field}:</span>{' '}
              <span className="text-accent-red line-through">{String(change.oldValue)}</span>
              {' -> '}
              <span className="text-accent-green">{String(change.newValue)}</span>
            </div>
          ))}
        </div>
      );
    }

    if (!Array.isArray(changes)) {
      return (
        <div className="mt-2 text-xs text-dark-text-muted space-y-1">
          {Object.entries(changes).map(([key, value]) => (
            <div key={key}>
              <span className="font-medium">{key}:</span> {JSON.stringify(value)}
            </div>
          ))}
        </div>
      );
    }

    return (
      <pre className="mt-1 text-xs bg-dark-bg-tertiary p-2 rounded overflow-auto max-h-32 text-dark-text-secondary">
        {JSON.stringify(changes, null, 2)}
      </pre>
    );
  };

  return (
    <div className="flex items-start gap-3">
      <div className="flex-shrink-0 w-8 h-8 bg-dark-bg-tertiary rounded-full flex items-center justify-center">
        <span className="text-xs font-medium text-dark-text-muted">
          {log.user?.name?.charAt(0) || '?'}
        </span>
      </div>
      <div className="flex-1 min-w-0">
        <p className="text-sm text-dark-text-primary">
          <span className="font-medium">{log.user?.name || 'Unknown'}</span>
          {' '}
          <span className="text-dark-text-secondary">{getMessage(log)}</span>
        </p>
        <p className="text-xs text-dark-text-muted">
          {new Date(log.createdAt).toLocaleString()}
        </p>
        {renderChanges(log.changes)}
      </div>
    </div>
  );
}
