import { useEffect, useState, useCallback } from 'react';
import { useParams, Link } from 'react-router-dom';
import { ArrowLeftIcon, PlusIcon, TrashIcon, CodeBracketIcon, Squares2X2Icon, ClockIcon, CalendarIcon, XMarkIcon, BeakerIcon, PencilIcon } from '@heroicons/react/24/outline';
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
import { twMerge } from 'tailwind-merge';
import { useProject } from '../contexts/ProjectContext';

function cn(...inputs: any[]) {
  return twMerge(clsx(inputs));
}

// Format serve value for display based on flag type
function formatServeValue(value: unknown, _flagType?: string): string {
  if (value === null || value === undefined) return 'Unknown';
  if (typeof value === 'boolean') return value ? 'True' : 'False';
  if (typeof value === 'number') return value.toString();
  if (typeof value === 'object') return JSON.stringify(value);
  return String(value);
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

  // New feature states
  const [activityLogs, setActivityLogs] = useState<AuditLog[]>([]);
  const [schedules, setSchedules] = useState<ScheduledChange[]>([]);
  const [showScheduleModal, setShowScheduleModal] = useState(false);
  const [rolloutValue, setRolloutValue] = useState<number>(100);
  const [rolloutSaving, setRolloutSaving] = useState(false);
  const [projectSegments, setProjectSegments] = useState<Segment[]>([]);
  const [isUpdating, setIsUpdating] = useState(false);

  // Load flag with environment state when env is selected
  useEffect(() => {
    if (!id || !selectedEnv) return;

    const loadFlagWithEnv = async () => {
      try {
        const data = await flags.getWithEnv(id, selectedEnv);
        setFlag(data);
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

  // Load activity logs and schedules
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

        // Also fetch segments for the project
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
      // Optimistic update
      const newEnabled = checked;
      setFlag({ ...flag, enabled: newEnabled });
      await flags.toggle(flag.id, selectedEnv, newEnabled);
      toast.success(`Flag ${newEnabled ? 'enabled' : 'disabled'}`);
    } catch (err) {
      // Revert optimistic update
      setFlag({ ...flag, enabled: !checked });
      toast.error('Failed to toggle flag');
    }
  };

  const handleDeleteRule = async (ruleId: string) => {
    if (!flag) return;
    const previousRules = flag.rules || [];
    try {
      setFlag({
        ...flag,
        rules: previousRules.filter((r) => r.id !== ruleId),
      });
      await rules.delete(ruleId);
      toast.success('Rule deleted');
    } catch (err) {
      // Revert optimistic update
      setFlag({ ...flag, rules: previousRules });
      toast.error('Failed to delete rule');
    }
  };

  const handleRuleUpdated = (updatedRule: Rule) => {
    if (!flag) return;
    setFlag({
      ...flag,
      rules: (flag.rules || []).map((r) => (r.id === updatedRule.id ? updatedRule : r)),
    });
    setEditingRule(null);
    toast.success('Rule updated');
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

  if (loading || contextLoading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600" />
      </div>
    );
  }

  if (error || !flag) {
    return (
      <div className="text-center py-12">
        <h3 className="text-lg font-medium text-red-600">{error || 'Flag not found'}</h3>
        <Link to="/flags" className={cn(buttonVariants.ghost, "mt-4")}>
          Back to flags
        </Link>
      </div>
    );
  }

  const flagRules = flag.rules || [];

  return (
    <div className="space-y-6">
      {/* Deleted Banner */}
      {flag.deletedAt && (
        <div className="bg-red-50 border-l-4 border-red-500 p-4">
          <div className="flex">
            <div className="flex-shrink-0">
              <TrashIcon className="h-5 w-5 text-red-500" aria-hidden="true" />
            </div>
            <div className="ml-3">
              <p className="text-sm text-red-700">
                This flag was deleted on {new Date(flag.deletedAt).toLocaleDateString()}.
                Review the configuration below, or restore it to make changes.
              </p>
            </div>
            <div className="ml-auto pl-3">
              <div className="-mx-1.5 -my-1.5">
                <Button
                  variant="danger"
                  size="sm"
                  onClick={async () => {
                    if (window.confirm('Are you sure you want to restore this flag?')) {
                      try {
                        await flags.restore(flag.id);
                        toast.success('Flag restored');
                        // Reload to reflect changes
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
        </div>
      )}

      {/* Header */}
      <div className="flex flex-col gap-4">
        <Link
          to="/flags"
          className="inline-flex items-center text-sm text-gray-500 hover:text-gray-700 w-fit"
        >
          <ArrowLeftIcon className="h-4 w-4 mr-1" />
          Back to flags
        </Link>
        <div className="flex items-start justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">{flag.name}</h1>
            <Badge variant="neutral" className="mt-2 font-mono text-xs">{flag.key}</Badge>
            {flag.description && (
              <p className="mt-2 text-gray-600 max-w-2xl">{flag.description}</p>
            )}
          </div>
          <div className="flex items-center gap-4">
            <div className="flex items-center gap-4 bg-white p-3 rounded-lg shadow-sm border border-gray-100">
              <span className="text-sm font-medium text-gray-700 mr-2">Status</span>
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
        <div className="border-b border-gray-200">
          <nav className="-mb-px flex space-x-8">
            {envList.map((env) => (
              <button
                key={env.id}
                onClick={() => selectEnvironment(env.id)}
                className={clsx(
                  selectedEnv === env.id
                    ? 'border-primary-500 text-primary-600'
                    : 'border-transparent text-gray-500 hover:border-gray-300 hover:text-gray-700',
                  'whitespace-nowrap border-b-2 py-4 px-1 text-sm font-medium flex items-center gap-2'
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
        <div className="px-6 py-4 border-b border-gray-100 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-gray-900">General Settings</h2>
        </div>
        <div className="p-6 space-y-6">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Name
                </label>
                <div className="flex gap-2">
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
                    className="flex-1 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm disabled:bg-gray-100"
                  />
                </div>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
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
                  className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm disabled:bg-gray-100"
                />
              </div>
            </div>

            <div className="space-y-4">
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Flag Type
                </label>
                <Badge variant="neutral" className="px-3 py-1 text-sm">{flag.type}</Badge>
                <p className="mt-1 text-xs text-gray-500">Flag type cannot be changed after creation.</p>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Default Value
                </label>
                <div className="flex flex-col gap-2">
                  {flag.type === 'boolean' ? (
                    <select
                      name="defaultValue"
                      value={String(flag.defaultValue)}
                      onChange={(e) => handleUpdateFlag({ defaultValue: parseValue(e.target.value, flag.type) })}
                      disabled={isUpdating || !!flag.deletedAt}
                      className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm disabled:bg-gray-100"
                    >
                      <option value="true">True</option>
                      <option value="false">False</option>
                    </select>
                  ) : flag.type === 'json' ? (
                    <div className="space-y-2">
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
                        className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono text-xs disabled:bg-gray-100"
                      />
                    </div>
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
                      className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm disabled:bg-gray-100"
                    />
                  )}
                  <p className="text-xs text-gray-500">Value served when no targeting rules match.</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </Card>

      {/* Rules */}
      <Card className={flag.deletedAt ? 'opacity-75 pointer-events-none' : ''}>
        <div className="px-6 py-4 border-b border-gray-100 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-gray-900">Targeting Rules</h2>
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
            <div className="text-center py-6">
              <p className="text-gray-500 font-medium">No targeting rules configured</p>
              <p className="text-sm text-gray-400 mt-1">
                All users will receive the <strong>Flag Default</strong> value.
              </p>
            </div>
          ) : (
            <div className="space-y-4">
              {flagRules.map((rule, index) => (
                <div
                  key={rule.id}
                  className="border border-gray-200 rounded-lg p-4 bg-white shadow-sm"
                >
                  <div className="flex items-start justify-between">
                    <div className="flex-1">
                      <div className="flex items-center gap-2 mb-3">
                        <Badge variant="default">Rule {index + 1}</Badge>
                        {rule.name && (
                          <span className="text-sm font-semibold text-gray-900">
                            {rule.name}
                          </span>
                        )}
                      </div>
                      <div className="space-y-2">
                        <div className="flex items-center gap-2">
                          <span className="text-xs font-bold text-gray-500 uppercase tracking-wider w-12">If</span>
                          <code className="text-sm bg-gray-50 px-2 py-1 rounded border border-gray-200 text-primary-700 font-mono">
                            {rule.condition}
                          </code>
                        </div>
                        {rule.segmentIds && rule.segmentIds.length > 0 && (
                          <div className="flex flex-wrap gap-1 mb-2">
                            <span className="text-xs font-bold text-gray-500 uppercase tracking-wider w-12 pt-1">With</span>
                            {rule.segmentIds.map(sid => {
                              const seg = projectSegments.find(s => s.id === sid);
                              return (
                                <Badge key={sid} variant="neutral" className="text-[10px]">
                                  In Segment: {seg?.name || 'Unknown'}
                                </Badge>
                              );
                            })}
                          </div>
                        )}
                        <div className="flex items-center gap-2">
                          <span className="text-xs font-bold text-gray-500 uppercase tracking-wider w-12">Then</span>
                          <span className="text-sm text-gray-900">
                            Serve <strong className="font-semibold text-primary-600">
                              {formatServeValue(rule.serveValue, flag.type)}
                            </strong>
                          </span>
                        </div>
                      </div>
                    </div>
                    <div className="flex items-center gap-1">
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-gray-400 hover:text-primary-600"
                        onClick={() => setEditingRule(rule)}
                        disabled={!!flag.deletedAt}
                      >
                        <PencilIcon className="h-5 w-5" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-gray-400 hover:text-red-600"
                        onClick={() => handleDeleteRule(rule.id)}
                        disabled={!!flag.deletedAt}
                      >
                        <TrashIcon className="h-5 w-5" />
                      </Button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </Card>

      {/* Rollout Percentage */}
      <Card className={flag.deletedAt ? 'opacity-75 pointer-events-none' : ''}>
        <div className="px-6 py-4 border-b border-gray-100">
          <h2 className="text-lg font-semibold text-gray-900">Rollout Percentage</h2>
          <p className="text-sm text-gray-500 mt-1">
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
                  className="flex-1 h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-primary-600"
                />
                <div className="flex items-center gap-2">
                  <input
                    type="number"
                    min="0"
                    max="100"
                    value={rolloutValue}
                    onChange={(e) => setRolloutValue(Math.min(100, Math.max(0, parseInt(e.target.value) || 0)))}
                    disabled={!!flag.deletedAt}
                    className="w-16 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm text-center"
                  />
                  <span className="text-sm text-gray-500">%</span>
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
              <p className="text-sm text-gray-500">Flag is disabled, rollout percentage is not applicable.</p>
            )}
          </div>
          {rolloutValue < 100 && (
            <p className="mt-3 text-sm text-amber-600">
              Only {rolloutValue}% of users will be eligible for this flag. The rest will receive the default value.
            </p>
          )}
        </div>
      </Card>

      {/* Scheduled Changes */}
      <Card className={flag.deletedAt ? 'opacity-75 pointer-events-none' : ''}>
        <div className="px-6 py-4 border-b border-gray-100 flex items-center justify-between">
          <div>
            <h2 className="text-lg font-semibold text-gray-900">Scheduled Changes</h2>
            <p className="text-sm text-gray-500 mt-1">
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
            <p className="text-gray-500 text-sm text-center py-4">No pending scheduled changes.</p>
          ) : (
            <div className="space-y-3">
              {schedules.filter(s => s.status === 'pending').map((schedule) => (
                <div
                  key={schedule.id}
                  className="flex items-center justify-between p-3 bg-amber-50 rounded-lg border border-amber-200"
                >
                  <div className="flex items-center gap-3">
                    <ClockIcon className="h-5 w-5 text-amber-600" />
                    <div>
                      <p className="text-sm font-medium text-gray-900">
                        {schedule.changeType === 'enable' && 'Enable flag'}
                        {schedule.changeType === 'disable' && 'Disable flag'}
                        {schedule.changeType === 'rollout' && `Set rollout to ${schedule.changeValue?.percentage}%`}
                      </p>
                      <p className="text-xs text-gray-500">
                        Scheduled for {new Date(schedule.scheduledAt).toLocaleString()}
                      </p>
                    </div>
                  </div>
                  <Button
                    size="sm"
                    variant="ghost"
                    className="text-red-600 hover:bg-red-50"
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
        <div className="px-6 py-4 border-b border-gray-100">
          <h2 className="text-lg font-semibold text-gray-900">Recent Activity</h2>
        </div>
        <div className="p-6">
          {activityLogs.length === 0 ? (
            <p className="text-gray-500 text-sm text-center py-4">No activity recorded yet.</p>
          ) : (
            <div className="space-y-4">
              {activityLogs.map((log) => (
                <AuditLogItem key={log.id} log={log} />
              ))}
            </div>
          )}
        </div>
      </Card>

      {/* Add Rule Modal */}
      {showRuleModal && selectedEnv && (
        <AddRuleModal
          flag={flag}
          envId={selectedEnv}
          availableSegments={projectSegments}
          onClose={() => setShowRuleModal(false)}
          onCreated={(rule) => {
            setFlag({ ...flag, rules: [...flagRules, rule] });
            setShowRuleModal(false);
            toast.success('Rule created');
          }}
        />
      )}

      {/* Edit Rule Modal */}
      {editingRule && selectedEnv && (
        <EditRuleModal
          flag={flag}
          rule={editingRule}
          availableSegments={projectSegments}
          onClose={() => setEditingRule(null)}
          onUpdated={handleRuleUpdated}
        />
      )}


      {/* Schedule Modal */}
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
      {/* Danger Zone */}
      {!flag.deletedAt && (
        <Card className="border-red-200 bg-red-50">
          <div className="px-6 py-4 border-b border-red-200">
            <h2 className="text-lg font-semibold text-red-900">Danger Zone</h2>
          </div>
          <div className="p-6">
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-red-900">Delete this flag</p>
                <p className="text-sm text-red-700 mt-1">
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
                      // Navigate back to list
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

  // Parse serve value based on flag type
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
    // Clear validation result when expression changes
    setValidationResult(null);
  }, []);

  // Debounced validation for advanced mode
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
        <div className="fixed inset-0 bg-gray-500 bg-opacity-75" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
          <form onSubmit={handleSubmit}>
            <div className="bg-white px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
              <h3 className="text-lg font-semibold leading-6 text-gray-900 mb-4">
                Add Targeting Rule
              </h3>
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700">
                    Rule Name (optional)
                  </label>
                  <input
                    type="text"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="e.g., Premium US Users"
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  />
                </div>

                <div>
                  <div className="flex items-center justify-between mb-2">
                    <label className="block text-sm font-medium text-gray-700">
                      Conditions
                    </label>
                    <div className="flex items-center gap-1 bg-gray-100 rounded-md p-0.5">
                      <button
                        type="button"
                        onClick={() => setMode('visual')}
                        className={clsx(
                          'inline-flex items-center px-2.5 py-1 text-xs font-medium rounded transition-colors',
                          mode === 'visual'
                            ? 'bg-white text-gray-900 shadow-sm'
                            : 'text-gray-600 hover:text-gray-900'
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
                            ? 'bg-white text-gray-900 shadow-sm'
                            : 'text-gray-600 hover:text-gray-900'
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
                        <div className="mt-3 p-2 bg-gray-50 rounded-md">
                          <p className="text-xs text-gray-500 mb-1">Generated expression:</p>
                          <code className="text-xs text-gray-700 font-mono break-all">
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
                          setValidationResult(null); // Explicitly clear error state while typing
                        }}
                        onBlur={validateCondition}
                        rows={3}
                        placeholder='user.country == "US" AND user.tier == "premium"'
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono"
                      />
                      <p className="mt-1 text-xs text-gray-500">
                        Use CEL (Common Expression Language) syntax
                      </p>
                      {validationResult && (
                        <p
                          className={clsx(
                            'mt-1 text-sm',
                            validationResult.valid ? 'text-green-600' : 'text-red-600'
                          )}
                        >
                          {validationResult.valid ? 'Valid expression' : validationResult.error}
                        </p>
                      )}
                    </div>
                  )}
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700">
                      Serve Value
                    </label>
                    {flag.type === 'boolean' ? (
                      <div className="mt-2 flex items-center gap-3">
                        <input
                          type="checkbox"
                          id="serveValue"
                          checked={serveValue === 'true'}
                          onChange={(e) => setServeValue(e.target.checked ? 'true' : 'false')}
                          className="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                        />
                        <label htmlFor="serveValue" className="text-sm text-gray-700">
                          {serveValue === 'true' ? 'True' : 'False'}
                        </label>
                      </div>
                    ) : flag.type === 'number' ? (
                      <input
                        type="number"
                        name="serveValue"
                        value={serveValue}
                        onChange={(e) => setServeValue(e.target.value)}
                        placeholder="Enter number value"
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        required
                      />
                    ) : flag.type === 'json' ? (
                      <textarea
                        value={serveValue}
                        onChange={(e) => setServeValue(e.target.value)}
                        placeholder='{"key": "value"}'
                        rows={3}
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono"
                        required
                      />
                    ) : (
                      <input
                        type="text"
                        value={serveValue}
                        onChange={(e) => setServeValue(e.target.value)}
                        placeholder="Enter value (e.g., welcome-us)"
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        required
                      />
                    )}
                  </div>
                </div>
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                disabled={loading || (!condition.trim() && segmentIds.length === 0) || (mode === 'advanced' && validationResult !== null && !validationResult.valid)}
                className="w-full sm:ml-3 sm:w-auto"
              >
                {loading ? 'Creating...' : 'Create Rule'}
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
                className="mt-3 w-full sm:mt-0 sm:w-auto"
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
  const [loading, setLoading] = useState(false);
  const [mode, setMode] = useState<'visual' | 'advanced'>('advanced');
  const [validationResult, setValidationResult] = useState<{
    valid: boolean;
    error?: string;
  } | null>(null);

  // Parse serve value based on flag type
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

  // Debounced validation for advanced mode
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
      const updatedRule = await rules.update(rule.id, {
        name,
        condition,
        serveValue: parseServeValue(serveValue, flag.type),
        segmentIds,
      });
      onUpdated(updatedRule);
    } catch (err) {
      toast.error('Failed to update rule');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-gray-500 bg-opacity-75" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
          <form onSubmit={handleSubmit}>
            <div className="bg-white px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
              <h3 className="text-lg font-semibold leading-6 text-gray-900 mb-4">
                Edit Targeting Rule
              </h3>
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700">
                    Rule Name (optional)
                  </label>
                  <input
                    type="text"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="e.g., Premium US Users"
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  />
                </div>

                <div>
                  <div className="flex items-center justify-between mb-2">
                    <label className="block text-sm font-medium text-gray-700">
                      Conditions
                    </label>
                    <div className="flex items-center gap-1 bg-gray-100 rounded-md p-0.5">
                      <button
                        type="button"
                        onClick={() => setMode('visual')}
                        className={clsx(
                          'inline-flex items-center px-2.5 py-1 text-xs font-medium rounded transition-colors',
                          mode === 'visual'
                            ? 'bg-white text-gray-900 shadow-sm'
                            : 'text-gray-600 hover:text-gray-900'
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
                            ? 'bg-white text-gray-900 shadow-sm'
                            : 'text-gray-600 hover:text-gray-900'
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
                        <div className="mt-3 p-2 bg-gray-50 rounded-md">
                          <p className="text-xs text-gray-500 mb-1">Generated expression:</p>
                          <code className="text-xs text-gray-700 font-mono break-all">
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
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono"
                      />
                      <p className="mt-1 text-xs text-gray-500">
                        Use CEL (Common Expression Language) syntax
                      </p>
                      {validationResult && (
                        <p
                          className={clsx(
                            'mt-1 text-sm',
                            validationResult.valid ? 'text-green-600' : 'text-red-600'
                          )}
                        >
                          {validationResult.valid ? 'Valid expression' : validationResult.error}
                        </p>
                      )}
                    </div>
                  )}
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-700">
                      Serve Value
                    </label>
                    {flag.type === 'boolean' ? (
                      <div className="mt-2 flex items-center gap-3">
                        <input
                          type="checkbox"
                          id="editServeValue"
                          checked={serveValue === 'true'}
                          onChange={(e) => setServeValue(e.target.checked ? 'true' : 'false')}
                          className="h-4 w-4 rounded border-gray-300 text-primary-600 focus:ring-primary-500"
                        />
                        <label htmlFor="editServeValue" className="text-sm text-gray-700">
                          {serveValue === 'true' ? 'True' : 'False'}
                        </label>
                      </div>
                    ) : flag.type === 'number' ? (
                      <input
                        type="number"
                        name="serveValue"
                        value={serveValue}
                        onChange={(e) => setServeValue(e.target.value)}
                        placeholder="Enter number value"
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        required
                      />
                    ) : flag.type === 'json' ? (
                      <textarea
                        value={serveValue}
                        onChange={(e) => setServeValue(e.target.value)}
                        placeholder='{"key": "value"}'
                        rows={3}
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono"
                        required
                      />
                    ) : (
                      <input
                        type="text"
                        value={serveValue}
                        onChange={(e) => setServeValue(e.target.value)}
                        placeholder="Enter value (e.g., welcome-us)"
                        className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                        required
                      />
                    )}
                  </div>
                </div>
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                disabled={loading || (!condition.trim() && segmentIds.length === 0) || (mode === 'advanced' && validationResult !== null && !validationResult.valid)}
                className="w-full sm:ml-3 sm:w-auto"
              >
                {loading ? 'Saving...' : 'Save Changes'}
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
                className="mt-3 w-full sm:mt-0 sm:w-auto"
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

  // Set default time to 1 hour from now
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
        <div className="fixed inset-0 bg-gray-500 bg-opacity-75" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-md">
          <form onSubmit={handleSubmit}>
            <div className="bg-white px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
              <h3 className="text-lg font-semibold leading-6 text-gray-900 mb-4">
                Schedule Change
              </h3>
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700">
                    Change Type
                  </label>
                  <select
                    value={changeType}
                    onChange={(e) => setChangeType(e.target.value as ScheduledChangeType)}
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  >
                    <option value="enable">Enable Flag</option>
                    <option value="disable">Disable Flag</option>
                    <option value="rollout">Change Rollout Percentage</option>
                  </select>
                </div>

                {changeType === 'rollout' && (
                  <div>
                    <label className="block text-sm font-medium text-gray-700">
                      Rollout Percentage
                    </label>
                    <div className="mt-1 flex items-center gap-2">
                      <input
                        type="range"
                        min="0"
                        max="100"
                        value={percentage}
                        onChange={(e) => setPercentage(parseInt(e.target.value))}
                        className="flex-1 h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-primary-600"
                      />
                      <input
                        type="number"
                        min="0"
                        max="100"
                        value={percentage}
                        onChange={(e) => setPercentage(Math.min(100, Math.max(0, parseInt(e.target.value) || 0)))}
                        className="w-16 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm text-center"
                      />
                      <span className="text-sm text-gray-500">%</span>
                    </div>
                  </div>
                )}

                <div>
                  <label className="block text-sm font-medium text-gray-700">
                    Scheduled Time
                  </label>
                  <input
                    type="datetime-local"
                    value={scheduledAt}
                    onChange={(e) => setScheduledAt(e.target.value)}
                    min={new Date().toISOString().slice(0, 16)}
                    required
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  />
                  <p className="mt-1 text-xs text-gray-500">
                    The change will be applied at this time automatically.
                  </p>
                </div>
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                disabled={loading || !scheduledAt}
                className="w-full sm:ml-3 sm:w-auto"
              >
                {loading ? 'Scheduling...' : 'Schedule'}
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
                className="mt-3 w-full sm:mt-0 sm:w-auto"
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

    // Special handling for rule updates to show nicer diffs
    if (log.entityType === 'rule' && Array.isArray(changes)) {
      return (
        <div className="mt-2 space-y-1">
          {changes.map((change: any, i: number) => (
            <div key={i} className="text-xs">
              <span className="font-medium text-gray-700">{change.field}:</span>{' '}
              <span className="text-red-600 line-through">{String(change.oldValue)}</span>
              {' -> '}
              <span className="text-green-600">{String(change.newValue)}</span>
            </div>
          ))}
        </div>
      );
    }

    // Default rendering for map-based changes
    if (!Array.isArray(changes)) {
      return (
        <div className="mt-2 text-xs text-gray-600 space-y-1">
          {Object.entries(changes).map(([key, value]) => (
            <div key={key}>
              <span className="font-medium">{key}:</span> {JSON.stringify(value)}
            </div>
          ))}
        </div>
      );
    }

    return (
      <pre className="mt-1 text-xs bg-gray-50 p-2 rounded overflow-auto max-h-32">
        {JSON.stringify(changes, null, 2)}
      </pre>
    );
  };

  return (
    <div className="flex items-start gap-3">
      <div className="flex-shrink-0 w-8 h-8 bg-gray-100 rounded-full flex items-center justify-center">
        <span className="text-xs font-medium text-gray-600">
          {log.user?.name?.charAt(0) || '?'}
        </span>
      </div>
      <div className="flex-1 min-w-0">
        <p className="text-sm text-gray-900">
          <span className="font-medium">{log.user?.name || 'Unknown'}</span>
          {' '}
          <span className="text-gray-600">{getMessage(log)}</span>
        </p>
        <p className="text-xs text-gray-500">
          {new Date(log.createdAt).toLocaleString()}
        </p>
        {renderChanges(log.changes)}
      </div>
    </div>
  );
}
