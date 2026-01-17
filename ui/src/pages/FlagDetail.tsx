import { useEffect, useState, useCallback } from 'react';
import { useParams, Link } from 'react-router-dom';
import { ArrowLeftIcon, PlusIcon, TrashIcon, CodeBracketIcon, Squares2X2Icon, ClockIcon, CalendarIcon, XMarkIcon, BeakerIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { flags, environments, rules, auditLogs, scheduledChanges, flagRollout, segments } from '../services/api';
import type { FlagWithEnv, Environment, Rule, Flag, AuditLog, ScheduledChange, ScheduledChangeType, Segment } from '../types';
import { clsx } from 'clsx';
import ConditionBuilder from '../components/ConditionBuilder';
import type { ConditionGroup } from '../utils/cel';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button, buttonVariants } from '../components/ui/Button';
import { Toggle } from '../components/ui/Toggle';
import { twMerge } from 'tailwind-merge';
import EvaluationModal from '../components/EvaluationModal';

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
  const [flag, setFlag] = useState<FlagWithEnv | null>(null);
  const [envList, setEnvList] = useState<Environment[]>([]);
  const [selectedEnv, setSelectedEnv] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [showRuleModal, setShowRuleModal] = useState(false);
  const [showVariationModal, setShowVariationModal] = useState(false);
  const [editingVariation, setEditingVariation] = useState<{ id: string; name: string; value: unknown } | null>(null);

  // New feature states
  const [activityLogs, setActivityLogs] = useState<AuditLog[]>([]);
  const [schedules, setSchedules] = useState<ScheduledChange[]>([]);
  const [showScheduleModal, setShowScheduleModal] = useState(false);
  const [rolloutValue, setRolloutValue] = useState<number>(100);
  const [rolloutSaving, setRolloutSaving] = useState(false);
  const [projectSegments, setProjectSegments] = useState<Segment[]>([]);
  const [showEvaluationModal, setShowEvaluationModal] = useState(false);

  // Load environments first
  useEffect(() => {
    if (!id) return;

    const loadData = async () => {
      try {
        const flagData: Flag = await flags.get(id);

        if (!flagData) {
          setError('Flag not found');
          setLoading(false);
          return;
        }

        const envData = await environments.list(flagData.projectId);
        setEnvList(envData || []);

        if (envData && envData.length > 0) {
          setSelectedEnv(envData[0].id);
        } else {
          setLoading(false);
        }
      } catch (err) {
        console.error('Failed to load flag:', err);
        setError(err instanceof Error ? err.message : 'Failed to load flag');
        setLoading(false);
      }
    };

    loadData();
  }, [id]);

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
    try {
      setFlag({
        ...flag,
        rules: (flag.rules || []).filter((r) => r.id !== ruleId),
      });
      await rules.delete(ruleId);
      toast.success('Rule deleted');
    } catch (err) {
      toast.error('Failed to delete rule');
      // In a real app we'd refetch or revert
    }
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

  if (loading) {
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

  const variations = flag.variations || [];
  const flagRules = flag.rules || [];

  return (
    <div className="space-y-6">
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
          <div className="flex items-center gap-4 bg-white p-3 rounded-lg shadow-sm border border-gray-100">
            <span className="text-sm font-medium text-gray-700 mr-2">Status</span>
            <Toggle checked={flag.enabled} onChange={handleToggle} />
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
                onClick={() => setSelectedEnv(env.id)}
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

      {/* Variations */}
      <Card>
        <div className="px-6 py-4 border-b border-gray-100 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-gray-900">Variations</h2>
          <Button
            size="sm"
            onClick={() => {
              setEditingVariation(null);
              setShowVariationModal(true);
            }}
          >
            <PlusIcon className="-ml-0.5 mr-1.5 h-4 w-4" />
            Add Variation
          </Button>
        </div>
        <div className="p-6">
          {variations.length === 0 ? (
            <p className="text-gray-500 text-sm">No variations defined. Add at least 2 variations to use targeting rules.</p>
          ) : (
            <div className="space-y-3">
              {variations.map((variation, index) => (
                <div
                  key={variation.id}
                  className="flex items-center justify-between p-3 bg-gray-50/50 rounded-md border border-gray-100"
                >
                  <div className="flex items-center gap-3">
                    <Badge variant="neutral" className="text-xs">
                      {index === 0 ? 'Default' : `#${index + 1}`}
                    </Badge>
                    <div>
                      <span className="font-medium text-gray-900">{variation.name}</span>
                      <code className="ml-2 text-xs text-gray-500 bg-gray-100 px-1.5 py-0.5 rounded border border-gray-200">
                        {JSON.stringify(variation.value)}
                      </code>
                    </div>
                  </div>
                  <div className="flex items-center gap-2">
                    <Button
                      variant="ghost"
                      size="sm"
                      onClick={() => {
                        setEditingVariation(variation);
                        setShowVariationModal(true);
                      }}
                    >
                      Edit
                    </Button>
                    {variations.length > 2 && (
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-red-600 hover:text-red-700 hover:bg-red-50"
                        onClick={async () => {
                          if (!confirm('Delete this variation?')) return;
                          try {
                            await flags.deleteVariation(flag.id, variation.id);
                            // Reload flag
                            const updated = await flags.getWithEnv(flag.id, selectedEnv!);
                            setFlag(updated);
                            toast.success('Variation deleted');
                          } catch {
                            toast.error('Failed to delete variation');
                          }
                        }}
                      >
                        <TrashIcon className="h-4 w-4" />
                      </Button>
                    )}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </Card>

      {/* Rules */}
      <Card>
        <div className="px-6 py-4 border-b border-gray-100 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-gray-900">Targeting Rules</h2>
          <Button
            size="sm"
            onClick={() => setShowRuleModal(true)}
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
                All users will receive the <strong>Default</strong> variation.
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
                              {rule.serveValue !== null && rule.serveValue !== undefined
                                ? formatServeValue(rule.serveValue, flag.type)
                                : variations.find((v) => v.id === rule.variationId)?.name || 'Unknown'}
                            </strong>
                            {rule.rolloutPercent !== undefined && (
                              <span className="ml-1 text-gray-500">(to {rule.rolloutPercent}% of users)</span>
                            )}
                          </span>
                        </div>
                      </div>
                    </div>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="text-gray-400 hover:text-red-600"
                      onClick={() => handleDeleteRule(rule.id)}
                    >
                      <TrashIcon className="h-5 w-5" />
                    </Button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </Card>

      {/* Rollout Percentage */}
      <Card>
        <div className="px-6 py-4 border-b border-gray-100">
          <h2 className="text-lg font-semibold text-gray-900">Rollout Percentage</h2>
          <p className="text-sm text-gray-500 mt-1">
            Control what percentage of users receive this flag. This applies before any targeting rules.
          </p>
        </div>
        <div className="p-6">
          <div className="flex flex-wrap items-center gap-3">
            <Button
              variant="secondary"
              onClick={() => setShowEvaluationModal(true)}
              className="gap-2"
            >
              <BeakerIcon className="h-4 w-4" />
              Test Targeting
            </Button>
            {flag.enabled ? (
              <>
                <input
                  type="range"
                  min="0"
                  max="100"
                  value={rolloutValue}
                  onChange={(e) => setRolloutValue(parseInt(e.target.value))}
                  className="flex-1 h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer accent-primary-600"
                />
                <div className="flex items-center gap-2">
                  <input
                    type="number"
                    min="0"
                    max="100"
                    value={rolloutValue}
                    onChange={(e) => setRolloutValue(Math.min(100, Math.max(0, parseInt(e.target.value) || 0)))}
                    className="w-16 rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 text-sm text-center"
                  />
                  <span className="text-sm text-gray-500">%</span>
                </div>
                <Button
                  size="sm"
                  onClick={handleRolloutSave}
                  disabled={rolloutSaving || rolloutValue === (flag?.rolloutPercentage ?? 100)}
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
      <Card>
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
                <div key={log.id} className="flex items-start gap-3">
                  <div className="flex-shrink-0 w-8 h-8 bg-gray-100 rounded-full flex items-center justify-center">
                    <span className="text-xs font-medium text-gray-600">
                      {log.user?.name?.charAt(0) || '?'}
                    </span>
                  </div>
                  <div className="flex-1 min-w-0">
                    <p className="text-sm text-gray-900">
                      <span className="font-medium">{log.user?.name || 'Unknown'}</span>
                      {' '}
                      <span className="text-gray-600">{log.action}</span>
                      {' '}
                      <span className="font-medium">{log.entityName}</span>
                    </p>
                    <p className="text-xs text-gray-500">
                      {new Date(log.createdAt).toLocaleString()}
                    </p>
                    {log.changes && Object.keys(log.changes).length > 0 && (
                      <details className="mt-1">
                        <summary className="text-xs text-primary-600 cursor-pointer hover:text-primary-700">
                          View changes
                        </summary>
                        <pre className="mt-1 text-xs bg-gray-50 p-2 rounded overflow-auto max-h-32">
                          {JSON.stringify(log.changes, null, 2)}
                        </pre>
                      </details>
                    )}
                  </div>
                </div>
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

      {/* Variation Modal */}
      {showVariationModal && (
        <VariationModal
          flag={flag}
          variation={editingVariation}
          onClose={() => {
            setShowVariationModal(false);
            setEditingVariation(null);
          }}
          onSaved={async () => {
            const updated = await flags.getWithEnv(flag.id, selectedEnv!);
            setFlag(updated);
            setShowVariationModal(false);
            setEditingVariation(null);
          }}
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

      {showEvaluationModal && flag && selectedEnv && (
        <EvaluationModal
          isOpen={showEvaluationModal}
          onClose={() => setShowEvaluationModal(false)}
          target={{
            type: 'flag',
            id: flag.id,
            name: flag.name,
            envId: selectedEnv
          }}
        />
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
  const [rolloutPercent, setRolloutPercent] = useState<number | undefined>(undefined);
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
        rolloutPercent,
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
                  <div>
                    <label className="block text-sm font-medium text-gray-700">
                      Rollout % (optional)
                    </label>
                    <input
                      type="number"
                      min="0"
                      max="100"
                      value={rolloutPercent ?? ''}
                      onChange={(e) =>
                        setRolloutPercent(
                          e.target.value ? parseInt(e.target.value) : undefined
                        )
                      }
                      placeholder="100"
                      className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                    />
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

function VariationModal({
  flag,
  variation,
  onClose,
  onSaved,
}: {
  flag: FlagWithEnv;
  variation: { id: string; name: string; value: unknown } | null;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [name, setName] = useState(variation?.name || '');
  const [value, setValue] = useState(
    variation ? JSON.stringify(variation.value) : ''
  );
  const [loading, setLoading] = useState(false);

  const parseValue = (val: string): unknown => {
    if (flag.type === 'boolean') {
      return val === 'true';
    } else if (flag.type === 'number') {
      return parseFloat(val) || 0;
    } else if (flag.type === 'json') {
      try {
        return JSON.parse(val);
      } catch {
        return {};
      }
    }
    return val;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      const parsedValue = parseValue(value);

      if (variation) {
        await flags.updateVariation(flag.id, variation.id, {
          name,
          value: parsedValue,
        });
        toast.success('Variation updated');
      } else {
        await flags.addVariation(flag.id, {
          name,
          value: parsedValue,
        });
        toast.success('Variation added');
      }
      onSaved();
    } catch (err) {
      toast.error(variation ? 'Failed to update variation' : 'Failed to add variation');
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
                {variation ? 'Edit Variation' : 'Add Variation'}
              </h3>
              <div className="space-y-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700">
                    Name
                  </label>
                  <input
                    type="text"
                    value={name}
                    onChange={(e) => setName(e.target.value)}
                    placeholder="e.g., Control, Treatment A, Treatment B"
                    required
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700">
                    Value ({flag.type})
                  </label>
                  {flag.type === 'boolean' ? (
                    <select
                      value={value}
                      onChange={(e) => setValue(e.target.value)}
                      className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                    >
                      <option value="true">true</option>
                      <option value="false">false</option>
                    </select>
                  ) : flag.type === 'json' ? (
                    <textarea
                      value={value}
                      onChange={(e) => setValue(e.target.value)}
                      placeholder='{"key": "value"}'
                      rows={4}
                      required
                      className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono"
                    />
                  ) : (
                    <input
                      type={flag.type === 'number' ? 'number' : 'text'}
                      value={value}
                      onChange={(e) => setValue(e.target.value)}
                      placeholder={flag.type === 'number' ? '0' : 'value'}
                      required
                      className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                    />
                  )}
                </div>
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                disabled={loading || !name.trim()}
                className="w-full sm:ml-3 sm:w-auto"
              >
                {loading ? 'Saving...' : variation ? 'Update' : 'Add'}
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
