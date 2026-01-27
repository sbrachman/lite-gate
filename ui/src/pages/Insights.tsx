import { useState, useEffect, useCallback, useMemo } from 'react';
import { useProject } from '../contexts/ProjectContext';
import { analytics } from '../services/api';
import { Card } from '../components/ui/Card';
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
    'bg-emerald-500',
    'bg-rose-500',
    'bg-blue-500',
    'bg-amber-500',
    'bg-purple-500',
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

function StatCard({ icon: Icon, label, value, subtext }: {
    icon: React.ElementType;
    label: string;
    value: string | number;
    subtext?: string;
}) {
    return (
        <Card className="p-4">
            <div className="flex items-center gap-3">
                <div className="p-2 bg-primary-50 rounded-lg">
                    <Icon className="h-5 w-5 text-primary-600" />
                </div>
                <div>
                    <p className="text-sm text-gray-500">{label}</p>
                    <p className="text-2xl font-semibold text-gray-900">
                        {typeof value === 'number' ? formatNumber(value) : value}
                    </p>
                    {subtext && <p className="text-xs text-gray-400">{subtext}</p>}
                </div>
            </div>
        </Card>
    );
}

function VariationBar({ counts, total }: { counts: Record<string, number>; total: number }) {
    const entries = Object.entries(counts).sort((a, b) => b[1] - a[1]);

    if (entries.length === 0 || total === 0) {
        return <div className="h-2 bg-gray-100 rounded-full" />;
    }

    return (
        <div className="space-y-1">
            <div className="flex h-2 rounded-full overflow-hidden bg-gray-100">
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
                        <span className="text-gray-600">
                            {formatVariationValue(value)}: <span className="font-medium">{formatPercent(count, total)}</span>
                        </span>
                    </div>
                ))}
            </div>
        </div>
    );
}

function FlagRow({ flag, onClick, isSelected }: {
    flag: FlagUsage & { stats?: FlagStats };
    onClick: () => void;
    isSelected: boolean;
}) {
    return (
        <div
            onClick={onClick}
            className={clsx(
                'p-4 border-b border-gray-100 cursor-pointer transition-colors',
                isSelected ? 'bg-primary-50' : 'hover:bg-gray-50'
            )}
        >
            <div className="flex items-center justify-between mb-2">
                <div>
                    <h4 className="font-medium text-gray-900">{flag.flagName}</h4>
                    <p className="text-xs text-gray-500 font-mono">{flag.flagKey}</p>
                </div>
                <ChevronRightIcon className="h-4 w-4 text-gray-400" />
            </div>
            <div className="grid grid-cols-2 gap-4 text-sm mb-2">
                <div>
                    <span className="text-gray-500">Evaluations:</span>{' '}
                    <span className="font-medium">{formatNumber(flag.evaluations)}</span>
                </div>
                <div>
                    <span className="text-gray-500">Users:</span>{' '}
                    <span className="font-medium">{formatNumber(flag.uniqueUsers)}</span>
                </div>
            </div>
            {flag.stats && flag.stats.variationCounts && (
                <VariationBar counts={flag.stats.variationCounts} total={flag.stats.totalEvaluations} />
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
                    <h2 className="text-xl font-semibold text-gray-900">{flag.flagName}</h2>
                    <p className="text-sm text-gray-500 font-mono">{flag.flagKey}</p>
                </div>
                <button onClick={onClose} className="p-1 hover:bg-gray-100 rounded-md">
                    <XMarkIcon className="h-5 w-5 text-gray-500" />
                </button>
            </div>

            {loading ? (
                <div className="flex items-center justify-center py-12">
                    <ArrowPathIcon className="h-8 w-8 text-gray-400 animate-spin" />
                </div>
            ) : (
                <>
                    <div className="grid grid-cols-2 gap-4">
                        <Card className="p-4 text-center">
                            <p className="text-3xl font-bold text-gray-900">
                                {formatNumber(stats?.totalEvaluations ?? 0)}
                            </p>
                            <p className="text-sm text-gray-500">Total Evaluations</p>
                        </Card>
                        <Card className="p-4 text-center">
                            <p className="text-3xl font-bold text-gray-900">
                                {formatNumber(stats?.uniqueUsers ?? 0)}
                            </p>
                            <p className="text-sm text-gray-500">Unique Users</p>
                        </Card>
                    </div>

                    <Card className="p-4">
                        <h3 className="font-medium text-gray-900 mb-4">Variation Distribution</h3>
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
                                                        <span className="font-mono text-sm">{formatVariationValue(value)}</span>
                                                    </div>
                                                    <span className="text-sm text-gray-600">
                                                        {formatNumber(count)} ({percent.toFixed(1)}%)
                                                    </span>
                                                </div>
                                                <div className="h-3 bg-gray-100 rounded-full overflow-hidden">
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
                            <p className="text-gray-500 text-sm">No variation data available</p>
                        )}
                    </Card>

                    <Card className="p-4">
                        <h3 className="font-medium text-gray-900 mb-4">Evaluation Reasons</h3>
                        {stats && stats.reasonCounts && Object.keys(stats.reasonCounts).length > 0 ? (
                            <div className="grid grid-cols-2 gap-3">
                                {Object.entries(stats.reasonCounts)
                                    .sort((a, b) => b[1] - a[1])
                                    .map(([reason, count]) => {
                                        const percent = stats.totalEvaluations > 0
                                            ? (count / stats.totalEvaluations) * 100
                                            : 0;
                                        return (
                                            <div key={reason} className="p-3 bg-gray-50 rounded-lg">
                                                <p className="text-sm text-gray-500">{reasonLabels[reason] || reason}</p>
                                                <p className="text-lg font-semibold text-gray-900">
                                                    {percent.toFixed(1)}%
                                                </p>
                                                <p className="text-xs text-gray-400">{formatNumber(count)} evaluations</p>
                                            </div>
                                        );
                                    })}
                            </div>
                        ) : (
                            <p className="text-gray-500 text-sm">No reason data available</p>
                        )}
                    </Card>

                    <Card className="p-4">
                        <h3 className="font-medium text-gray-900 mb-4">Evaluations Over Time</h3>
                        {timeSeries.length > 0 ? (
                            <>
                                <div className="h-32 flex items-end gap-0.5">
                                    {timeSeries.map((point, i) => (
                                        <div
                                            key={i}
                                            className="flex-1 bg-primary-500 rounded-t opacity-80 hover:opacity-100 transition-opacity cursor-pointer group relative"
                                            style={{
                                                height: `${(point.value / maxTimeValue) * 100}%`,
                                                minHeight: point.value > 0 ? '2px' : '0',
                                            }}
                                        >
                                            <div className="absolute bottom-full left-1/2 -translate-x-1/2 mb-1 hidden group-hover:block z-10">
                                                <div className="bg-gray-900 text-white text-xs rounded px-2 py-1 whitespace-nowrap">
                                                    {formatTime(point.timestamp)}: {point.value.toLocaleString()}
                                                </div>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                                <div className="flex justify-between mt-2 text-xs text-gray-400">
                                    <span>{formatTime(timeSeries[0].timestamp)}</span>
                                    <span>{formatTime(timeSeries[timeSeries.length - 1].timestamp)}</span>
                                </div>
                            </>
                        ) : (
                            <p className="text-gray-500 text-sm">No time series data available</p>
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
    const [flagsWithStats, setFlagsWithStats] = useState<(FlagUsage & { stats?: FlagStats })[]>([]);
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

            const [summaryData, topFlagsData] = await Promise.all([
                analytics.getProjectSummary(selectedProject.id, selectedEnvironment.id, startTime, endTime),
                analytics.getTopFlags(selectedProject.id, selectedEnvironment.id, startTime, endTime, 50),
            ]);

            setSummary(summaryData);

            const flagsData = topFlagsData ?? [];
            let flagsWithStatsData: (FlagUsage & { stats?: FlagStats })[] = flagsData;

            if (flagsData.length > 0) {
                try {
                    const flagIds = flagsData.map(f => f.flagId);
                    const batchStats = await analytics.getBatchFlagStats(
                        selectedProject.id,
                        selectedEnvironment.id,
                        flagIds,
                        startTime,
                        endTime
                    );
                    flagsWithStatsData = flagsData.map(flag => ({
                        ...flag,
                        stats: batchStats[flag.flagId],
                    }));
                } catch {
                    flagsWithStatsData = flagsData;
                }
            }

            setFlagsWithStats(flagsWithStatsData);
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
                <ArrowPathIcon className="h-8 w-8 text-gray-400 animate-spin" />
            </div>
        );
    }

    if (!selectedProject) {
        return (
            <div className="text-center py-12">
                <h2 className="text-lg font-medium text-gray-900">No project selected</h2>
                <p className="mt-2 text-sm text-gray-500">Please select a project to view analytics.</p>
            </div>
        );
    }

    return (
        <div className="space-y-6">
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight text-gray-900">Flag Analytics</h1>
                    <p className="mt-1 text-sm text-gray-500">
                        Monitor flag evaluations and user distribution for {selectedProject.name}
                    </p>
                </div>
                <div className="flex items-center gap-3">
                    <select
                        value={selectedEnvironment?.id ?? ''}
                        onChange={(e) => selectEnvironment(e.target.value)}
                        className="px-3 py-1.5 text-sm border border-gray-200 rounded-md bg-white"
                    >
                        {environments.map((env) => (
                            <option key={env.id} value={env.id}>
                                {env.name}
                            </option>
                        ))}
                    </select>

                    <button
                        onClick={fetchAnalytics}
                        disabled={loading}
                        className="p-2 text-gray-500 hover:text-gray-700 rounded-md hover:bg-gray-100 disabled:opacity-50"
                        title="Refresh"
                    >
                        <ArrowPathIcon className={clsx("h-5 w-5", loading && "animate-spin")} />
                    </button>

                    <div className="flex bg-white rounded-md shadow-sm border border-gray-200 p-1">
                        {(['1h', '24h', '7d', '30d'] as TimePeriod[]).map((p) => (
                            <button
                                key={p}
                                onClick={() => setPeriod(p)}
                                className={clsx(
                                    "px-3 py-1.5 text-sm font-medium rounded-md transition-all",
                                    period === p
                                        ? "bg-primary-50 text-primary-700 shadow-sm"
                                        : "text-gray-500 hover:text-gray-900"
                                )}
                            >
                                {p}
                            </button>
                        ))}
                    </div>
                </div>
            </div>

            {error && (
                <div className="bg-red-50 border border-red-200 rounded-lg p-4">
                    <p className="text-sm text-red-600">{error}</p>
                </div>
            )}

            <div className="grid grid-cols-1 md:grid-cols-4 gap-4">
                <StatCard
                    icon={ChartBarIcon}
                    label="Total Evaluations"
                    value={summary?.totalEvaluations ?? 0}
                    subtext={PERIOD_CONFIG[period].label}
                />
                <StatCard
                    icon={UsersIcon}
                    label="Unique Users"
                    value={summary?.uniqueUsers ?? 0}
                    subtext={PERIOD_CONFIG[period].label}
                />
                <StatCard
                    icon={FlagIcon}
                    label="Active Flags"
                    value={summary?.activeFlags ?? 0}
                    subtext="With evaluations"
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
                />
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <Card className="lg:col-span-1 p-0 overflow-hidden">
                    <div className="px-4 py-3 border-b border-gray-100 bg-gray-50">
                        <h2 className="font-semibold text-gray-900">Flags by Usage</h2>
                        <p className="text-xs text-gray-500">Click a flag to see detailed analytics</p>
                    </div>
                    <div className="max-h-[600px] overflow-y-auto">
                        {loading ? (
                            <div className="flex items-center justify-center py-12">
                                <ArrowPathIcon className="h-6 w-6 text-gray-400 animate-spin" />
                            </div>
                        ) : flagsWithStats.length > 0 ? (
                            flagsWithStats.map((flag) => (
                                <FlagRow
                                    key={flag.flagId}
                                    flag={flag}
                                    onClick={() => setSelectedFlag(flag)}
                                    isSelected={selectedFlag?.flagId === flag.flagId}
                                />
                            ))
                        ) : (
                            <div className="text-center py-12 text-gray-500">
                                <FlagIcon className="h-8 w-8 mx-auto mb-2 text-gray-300" />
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
                        <div className="flex flex-col items-center justify-center h-full py-12 text-gray-500">
                            <ChartBarIcon className="h-12 w-12 mb-4 text-gray-300" />
                            <h3 className="text-lg font-medium text-gray-900">Select a Flag</h3>
                            <p className="text-sm text-center mt-1">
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
