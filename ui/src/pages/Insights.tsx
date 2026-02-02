import { useState, useEffect, useCallback, useMemo } from 'react';
import { useProject } from '../contexts/ProjectContext';
import { analytics } from '../services/api';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import {
    ArrowPathIcon,
    ChartBarIcon,
    UsersIcon,
    FlagIcon,
    ClockIcon,
    ChevronRightIcon,
    XMarkIcon,
} from '@heroicons/react/24/outline';
import { clsx } from 'clsx';
import type { AnalyticsSummary, FlagUsage, FlagStats, TimeSeriesPoint } from '../types';

type TimePeriod = '1h' | '24h' | '7d' | '30d';

interface PeriodConfig {
    duration: number;
    granularity: 'hour' | 'day' | 'week';
    label: string;
}

const PERIOD_CONFIG: Record<TimePeriod, PeriodConfig> = {
    '1h': { duration: 1, granularity: 'hour', label: 'Last hour' },
    '24h': { duration: 24, granularity: 'hour', label: 'Last 24 hours' },
    '7d': { duration: 24 * 7, granularity: 'day', label: 'Last 7 days' },
    '30d': { duration: 24 * 30, granularity: 'day', label: 'Last 30 days' },
};

const VARIATION_COLORS = [
    'bg-accent-green',
    'bg-accent-red',
    'bg-accent-blue',
    'bg-accent-amber',
    'bg-accent-purple',
    'bg-cyan-500',
];

function formatNumber(num: number): string {
    if (num >= 1_000_000) return (num / 1_000_000).toFixed(1) + 'M';
    if (num >= 1_000) return (num / 1_000).toFixed(1) + 'K';
    return num.toLocaleString();
}

function formatPercent(value: number, total: number): string {
    if (total === 0) return '0%';
    return ((value / total) * 100).toFixed(1) + '%';
}

function getTimeRange(period: TimePeriod): { startTime: string; endTime: string } {
    const now = new Date();
    const config = PERIOD_CONFIG[period];
    const startTime = new Date(now.getTime() - config.duration * 60 * 60 * 1000);
    return { startTime: startTime.toISOString(), endTime: now.toISOString() };
}

function formatVariationValue(value: unknown): string {
    if (typeof value === 'boolean') return value ? 'true' : 'false';
    if (typeof value === 'string') return value.length > 20 ? value.slice(0, 20) + '...' : value;
    if (typeof value === 'number') return value.toString();
    if (value === null) return 'null';
    return JSON.stringify(value).slice(0, 20);
}

function StatCard({ icon: Icon, label, value, subtext, color }: {
    icon: React.ElementType;
    label: string;
    value: string | number;
    subtext?: string;
    color?: string;
}) {
    return (
        <Card className="p-4">
            <div className="flex items-center gap-3">
                <div className={clsx("p-2 rounded-md", color || "bg-accent-blue/10")}>
                    <Icon className={clsx("h-5 w-5", color ? color.replace('/10', '') : "text-accent-blue")} />
                </div>
                <div>
                    <p className="text-xs text-dark-text-muted uppercase tracking-wider">{label}</p>
                    <p className="text-2xl font-bold text-dark-text-primary font-mono">
                        {typeof value === 'number' ? formatNumber(value) : value}
                    </p>
                    {subtext && <p className="text-xs text-dark-text-muted">{subtext}</p>}
                </div>
            </div>
        </Card>
    );
}

function VariationBar({ counts, total }: { counts: Record<string, number>; total: number }) {
    const entries = Object.entries(counts).sort((a, b) => b[1] - a[1]);

    if (entries.length === 0 || total === 0) {
        return <div className="h-2 bg-dark-bg-tertiary rounded-full" />;
    }

    return (
        <div className="space-y-1">
            <div className="flex h-2 rounded-full overflow-hidden bg-dark-bg-tertiary">
                {entries.map(([value, count], i) => (
                    <div
                        key={value}
                        className={clsx(VARIATION_COLORS[i % VARIATION_COLORS.length], 'transition-all')}
                        style={{ width: `${(count / total) * 100}%` }}
                        title={`${formatVariationValue(value)}: ${formatPercent(count, total)}`}
                    />
                ))}
            </div>
            <div className="flex flex-wrap gap-x-3 gap-y-1">
                {entries.map(([value, count], i) => (
                    <div key={value} className="flex items-center gap-1.5 text-xs">
                        <div className={clsx('w-2 h-2 rounded-full', VARIATION_COLORS[i % VARIATION_COLORS.length])} />
                        <span className="text-dark-text-muted">
                            {formatVariationValue(value)}: <span className="font-medium text-dark-text-secondary">{formatPercent(count, total)}</span>
                        </span>
                    </div>
                ))}
            </div>
        </div>
    );
}

function FlagRow({ flag, onClick, isSelected }: {
    flag: FlagUsage;
    onClick: () => void;
    isSelected: boolean;
}) {
    return (
        <div
            onClick={onClick}
            className={clsx(
                'p-4 border-b border-dark-border-subtle cursor-pointer transition-colors',
                isSelected ? 'bg-accent-blue/10' : 'hover:bg-dark-bg-tertiary'
            )}
        >
            <div className="flex items-center justify-between mb-2">
                <div>
                    <h4 className="font-medium text-dark-text-primary">{flag.flagName}</h4>
                    <p className="text-xs text-dark-text-muted font-mono">{flag.flagKey}</p>
                </div>
                <ChevronRightIcon className="h-4 w-4 text-dark-text-muted" />
            </div>
            <div className="grid grid-cols-2 gap-4 text-sm mb-2">
                <div>
                    <span className="text-dark-text-muted">Evaluations:</span>{' '}
                    <span className="font-medium text-dark-text-primary">{formatNumber(flag.evaluations)}</span>
                </div>
                <div>
                    <span className="text-dark-text-muted">Users:</span>{' '}
                    <span className="font-medium text-dark-text-primary">{formatNumber(flag.uniqueUsers)}</span>
                </div>
            </div>
            {flag.variationCounts && (
                <VariationBar counts={flag.variationCounts} total={flag.evaluations} />
            )}
        </div>
    );
}

function FlagDetailView({
    flag,
    stats,
    timeSeries,
    period,
    loading,
    onClose,
}: {
    flag: FlagUsage;
    stats: FlagStats | null;
    timeSeries: TimeSeriesPoint[];
    period: TimePeriod;
    loading: boolean;
    onClose: () => void;
}) {
    const maxTimeValue = useMemo(() => Math.max(...timeSeries.map(t => t.value), 1), [timeSeries]);

    const formatTime = (timestamp: string) => {
        const date = new Date(timestamp);
        if (period === '1h' || period === '24h') {
            return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
        }
        return date.toLocaleDateString([], { month: 'short', day: 'numeric' });
    };

    const reasonLabels: Record<string, string> = {
        rule_match: 'Rule Match',
        default: 'Default Value',
        rollout: 'Rollout',
        disabled: 'Flag Disabled',
    };

    return (
        <div className="space-y-6">
            <div className="flex items-start justify-between">
                <div>
                    <h2 className="text-xl font-bold text-dark-text-primary font-mono">{flag.flagName}</h2>
                    <p className="text-sm text-dark-text-muted font-mono">{flag.flagKey}</p>
                </div>
                <button onClick={onClose} className="p-1 hover:bg-dark-bg-tertiary rounded-md transition-colors">
                    <XMarkIcon className="h-5 w-5 text-dark-text-muted" />
                </button>
            </div>

            {loading ? (
                <div className="flex items-center justify-center py-12">
                    <ArrowPathIcon className="h-8 w-8 text-dark-text-muted animate-spin" />
                </div>
            ) : (
                <>
                    <div className="grid grid-cols-2 gap-4">
                        <Card className="p-4 text-center">
                            <p className="text-3xl font-bold text-dark-text-primary font-mono">
                                {formatNumber(stats?.totalEvaluations ?? 0)}
                            </p>
                            <p className="text-sm text-dark-text-muted">Total Evaluations</p>
                        </Card>
                        <Card className="p-4 text-center">
                            <p className="text-3xl font-bold text-dark-text-primary font-mono">
                                {formatNumber(stats?.uniqueUsers ?? 0)}
                            </p>
                            <p className="text-sm text-dark-text-muted">Unique Users</p>
                        </Card>
                    </div>

                    <Card className="p-4">
                        <h3 className="font-medium text-dark-text-primary mb-4">Variation Distribution</h3>
                        {stats && stats.variationCounts && Object.keys(stats.variationCounts).length > 0 ? (
                            <div className="space-y-3">
                                {Object.entries(stats.variationCounts)
                                    .sort((a, b) => b[1] - a[1])
                                    .map(([value, count], i) => {
                                        const percent = stats.totalEvaluations > 0
                                            ? (count / stats.totalEvaluations) * 100
                                            : 0;
                                        return (
                                            <div key={value}>
                                                <div className="flex items-center justify-between mb-1">
                                                    <div className="flex items-center gap-2">
                                                        <div className={clsx(
                                                            'w-3 h-3 rounded-full',
                                                            VARIATION_COLORS[i % VARIATION_COLORS.length]
                                                        )} />
                                                        <span className="font-mono text-sm text-dark-text-primary">{formatVariationValue(value)}</span>
                                                    </div>
                                                    <span className="text-sm text-dark-text-secondary">
                                                        {formatNumber(count)} ({percent.toFixed(1)}%)
                                                    </span>
                                                </div>
                                                <div className="h-3 bg-dark-bg-tertiary rounded-full overflow-hidden">
                                                    <div
                                                        className={clsx(VARIATION_COLORS[i % VARIATION_COLORS.length], 'h-full rounded-full transition-all')}
                                                        style={{ width: `${percent}%` }}
                                                    />
                                                </div>
                                            </div>
                                        );
                                    })}
                            </div>
                        ) : (
                            <p className="text-dark-text-muted text-sm">No variation data available</p>
                        )}
                    </Card>

                    <Card className="p-4">
                        <h3 className="font-medium text-dark-text-primary mb-4">Evaluation Reasons</h3>
                        {stats && stats.reasonCounts && Object.keys(stats.reasonCounts).length > 0 ? (
                            <div className="grid grid-cols-2 gap-3">
                                {Object.entries(stats.reasonCounts)
                                    .sort((a, b) => b[1] - a[1])
                                    .map(([reason, count]) => {
                                        const percent = stats.totalEvaluations > 0
                                            ? (count / stats.totalEvaluations) * 100
                                            : 0;
                                        return (
                                            <div key={reason} className="p-3 bg-dark-bg-tertiary rounded-md border border-dark-border-subtle">
                                                <p className="text-sm text-dark-text-muted">{reasonLabels[reason] || reason}</p>
                                                <p className="text-lg font-bold text-dark-text-primary font-mono">
                                                    {percent.toFixed(1)}%
                                                </p>
                                                <p className="text-xs text-dark-text-muted">{formatNumber(count)} evaluations</p>
                                            </div>
                                        );
                                    })}
                            </div>
                        ) : (
                            <p className="text-dark-text-muted text-sm">No reason data available</p>
                        )}
                    </Card>

                    <Card className="p-4">
                        <h3 className="font-medium text-dark-text-primary mb-4">Evaluations Over Time</h3>
                        {timeSeries.length > 0 ? (
                            <>
                                <div className="h-32 flex items-end gap-0.5">
                                    {timeSeries.map((point, i) => (
                                        <div
                                            key={i}
                                            className="flex-1 bg-accent-blue rounded-t opacity-80 hover:opacity-100 transition-opacity cursor-pointer group relative"
                                            style={{
                                                height: `${(point.value / maxTimeValue) * 100}%`,
                                                minHeight: point.value > 0 ? '2px' : '0',
                                            }}
                                        >
                                            <div className="absolute bottom-full left-1/2 -translate-x-1/2 mb-1 hidden group-hover:block z-10">
                                                <div className="bg-dark-bg-elevated text-dark-text-primary text-xs rounded px-2 py-1 whitespace-nowrap border border-dark-border-subtle shadow-lg">
                                                    {formatTime(point.timestamp)}: {point.value.toLocaleString()}
                                                </div>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                                <div className="flex justify-between mt-2 text-xs text-dark-text-muted">
                                    <span>{formatTime(timeSeries[0].timestamp)}</span>
                                    <span>{formatTime(timeSeries[timeSeries.length - 1].timestamp)}</span>
                                </div>
                            </>
                        ) : (
                            <p className="text-dark-text-muted text-sm">No time series data available</p>
                        )}
                    </Card>
                </>
            )}
        </div>
    );
}

export default function Insights() {
    const { selectedProject, selectedEnvironment, environments, selectEnvironment, loading: projectLoading } = useProject();
    const [period, setPeriod] = useState<TimePeriod>('24h');
    const [summary, setSummary] = useState<AnalyticsSummary | null>(null);
    const [flags, setFlags] = useState<FlagUsage[]>([]);
    const [selectedFlag, setSelectedFlag] = useState<FlagUsage | null>(null);
    const [selectedFlagStats, setSelectedFlagStats] = useState<FlagStats | null>(null);
    const [selectedFlagTimeSeries, setSelectedFlagTimeSeries] = useState<TimeSeriesPoint[]>([]);
    const [loading, setLoading] = useState(true);
    const [detailLoading, setDetailLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const fetchAnalytics = useCallback(async () => {
        if (!selectedProject || !selectedEnvironment) return;

        setLoading(true);
        setError(null);

        try {
            const { startTime, endTime } = getTimeRange(period);
            const summaryData = await analytics.getProjectSummary(selectedProject.id, selectedEnvironment.id, startTime, endTime);

            setSummary(summaryData);
            setFlags(summaryData.topFlags ?? []);
        } catch (err) {
            console.error('Failed to fetch analytics:', err);
            setError(err instanceof Error ? err.message : 'Failed to fetch analytics');
        } finally {
            setLoading(false);
        }
    }, [selectedProject, selectedEnvironment, period]);

    const fetchFlagDetails = useCallback(async (flag: FlagUsage) => {
        if (!selectedEnvironment) return;

        setDetailLoading(true);
        const { startTime, endTime } = getTimeRange(period);

        try {
            const [stats, timeSeriesResp] = await Promise.all([
                analytics.getFlagStats(flag.flagId, selectedEnvironment.id, startTime, endTime),
                analytics.getFlagTimeSeries(
                    flag.flagId,
                    selectedEnvironment.id,
                    startTime,
                    endTime,
                    PERIOD_CONFIG[period].granularity
                ),
            ]);

            setSelectedFlagStats(stats);
            setSelectedFlagTimeSeries(timeSeriesResp?.data ?? []);
        } catch (err) {
            console.error('Failed to fetch flag details:', err);
        } finally {
            setDetailLoading(false);
        }
    }, [selectedEnvironment, period]);

    useEffect(() => {
        fetchAnalytics();
    }, [fetchAnalytics]);

    useEffect(() => {
        if (selectedFlag) {
            fetchFlagDetails(selectedFlag);
        }
    }, [selectedFlag, fetchFlagDetails]);

    useEffect(() => {
        const interval = setInterval(fetchAnalytics, 30000);
        return () => clearInterval(interval);
    }, [fetchAnalytics]);

    if (projectLoading) {
        return (
            <div className="flex items-center justify-center h-64">
                <ArrowPathIcon className="h-8 w-8 text-dark-text-muted animate-spin" />
            </div>
        );
    }

    if (!selectedProject) {
        return (
            <div className="text-center py-12">
                <h2 className="text-lg font-medium text-dark-text-primary">No project selected</h2>
                <p className="mt-2 text-sm text-dark-text-muted">Please select a project to view analytics.</p>
            </div>
        );
    }

    return (
        <div className="space-y-6">
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight text-dark-text-primary font-mono">Flag Analytics</h1>
                    <p className="mt-1 text-sm text-dark-text-secondary">
                        Monitor flag evaluations and user distribution for {selectedProject.name}
                    </p>
                </div>
                <div className="flex items-center gap-3">
                    <select
                        value={selectedEnvironment?.id ?? ''}
                        onChange={(e) => selectEnvironment(e.target.value)}
                        className="px-3 py-1.5 text-sm border border-dark-border-subtle rounded-md bg-dark-bg-tertiary text-dark-text-primary focus:outline-none focus:border-dark-border-focus"
                    >
                        {environments.map((env) => (
                            <option key={env.id} value={env.id}>
                                {env.name}
                            </option>
                        ))}
                    </select>

                    <Button
                        variant="ghost"
                        size="sm"
                        onClick={fetchAnalytics}
                        disabled={loading}
                    >
                        <ArrowPathIcon className={clsx("h-4 w-4", loading && "animate-spin")} />
                    </Button>

                    <div className="flex bg-dark-bg-tertiary rounded-md p-1 border border-dark-border-subtle">
                        {(['1h', '24h', '7d', '30d'] as TimePeriod[]).map((p) => (
                            <button
                                key={p}
                                onClick={() => setPeriod(p)}
                                className={clsx(
                                    "px-3 py-1.5 text-xs font-medium rounded transition-all",
                                    period === p
                                        ? "bg-dark-bg-secondary text-dark-text-primary"
                                        : "text-dark-text-muted hover:text-dark-text-secondary"
                                )}
                            >
                                {p}
                            </button>
                        ))}
                    </div>
                </div>
            </div>

            {error && (
                <div className="bg-accent-red/10 border border-accent-red/20 rounded-md p-4">
                    <p className="text-sm text-accent-red">{error}</p>
                </div>
            )}

            <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                <StatCard
                    icon={ChartBarIcon}
                    label="Total Evaluations"
                    value={summary?.totalEvaluations ?? 0}
                    subtext={PERIOD_CONFIG[period].label}
                    color="bg-accent-blue/10 text-accent-blue"
                />
                <StatCard
                    icon={UsersIcon}
                    label="Unique Users"
                    value={summary?.uniqueUsers ?? 0}
                    subtext={PERIOD_CONFIG[period].label}
                    color="bg-accent-purple/10 text-accent-purple"
                />
                <StatCard
                    icon={FlagIcon}
                    label="Active Flags"
                    value={summary?.activeFlags ?? 0}
                    subtext="With evaluations"
                    color="bg-accent-green/10 text-accent-green"
                />
                <StatCard
                    icon={ClockIcon}
                    label="Avg per Flag"
                    value={
                        summary && summary.activeFlags > 0
                            ? Math.round(summary.totalEvaluations / summary.activeFlags)
                            : 0
                    }
                    subtext="Evaluations"
                    color="bg-accent-amber/10 text-accent-amber"
                />
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <Card className="lg:col-span-1 p-0 overflow-hidden">
                    <div className="px-4 py-3 border-b border-dark-border-subtle bg-dark-bg-tertiary">
                        <h2 className="font-medium text-dark-text-primary">Flags by Usage</h2>
                        <p className="text-xs text-dark-text-muted">Click a flag to see detailed analytics</p>
                    </div>
                    <div className="max-h-[600px] overflow-y-auto">
                        {loading ? (
                            <div className="flex items-center justify-center py-12">
                                <ArrowPathIcon className="h-6 w-6 text-dark-text-muted animate-spin" />
                            </div>
                        ) : flags.length > 0 ? (
                            flags.map((flag) => (
                                <FlagRow
                                    key={flag.flagId}
                                    flag={flag}
                                    onClick={() => setSelectedFlag(flag)}
                                    isSelected={selectedFlag?.flagId === flag.flagId}
                                />
                            ))
                        ) : (
                            <div className="text-center py-12 text-dark-text-muted">
                                <FlagIcon className="h-8 w-8 mx-auto mb-2 opacity-50" />
                                <p>No flag evaluations yet</p>
                                <p className="text-sm">Evaluations will appear here when SDKs evaluate flags</p>
                            </div>
                        )}
                    </div>
                </Card>

                <Card className="lg:col-span-2 p-6">
                    {selectedFlag ? (
                        <FlagDetailView
                            flag={selectedFlag}
                            stats={selectedFlagStats}
                            timeSeries={selectedFlagTimeSeries}
                            period={period}
                            loading={detailLoading}
                            onClose={() => setSelectedFlag(null)}
                        />
                    ) : (
                        <div className="flex flex-col items-center justify-center h-full py-12 text-dark-text-muted">
                            <div className="h-12 w-12 rounded-full bg-dark-bg-tertiary flex items-center justify-center mb-4">
                                <ChartBarIcon className="h-6 w-6" />
                            </div>
                            <h3 className="text-lg font-medium text-dark-text-primary">Select a Flag</h3>
                            <p className="text-sm text-center mt-1 max-w-sm">
                                Click on a flag from the list to see detailed analytics including
                                variation distribution, evaluation reasons, and trends over time.
                            </p>
                        </div>
                    )}
                </Card>
            </div>
        </div>
    );
}
