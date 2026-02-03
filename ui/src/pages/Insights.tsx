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
    ArrowTrendingUpIcon,
    ArrowTrendingDownIcon,
    XMarkIcon,
} from '@heroicons/react/24/outline';
import { clsx } from 'clsx';
import type { AnalyticsSummary, FlagUsage, FlagStats, TimeSeriesPoint } from '../types';

type TimePeriod = '1h' | '24h' | '7d' | '30d';

interface PeriodConfig {
    duration: number;
    granularity: 'hour' | 'day' | 'week';
    label: string;
    shortLabel: string;
}

const PERIOD_CONFIG: Record<TimePeriod, PeriodConfig> = {
    '1h': { duration: 1, granularity: 'hour', label: 'Last hour', shortLabel: '1h' },
    '24h': { duration: 24, granularity: 'hour', label: 'Last 24 hours', shortLabel: '24h' },
    '7d': { duration: 24 * 7, granularity: 'day', label: 'Last 7 days', shortLabel: '7d' },
    '30d': { duration: 24 * 30, granularity: 'day', label: 'Last 30 days', shortLabel: '30d' },
};

const CHART_COLORS = {
    blue: { fill: 'rgba(59, 130, 246, 0.15)', stroke: '#3b82f6', gradient: ['#3b82f6', '#1d4ed8'] },
    green: { fill: 'rgba(34, 197, 94, 0.15)', stroke: '#22c55e', gradient: ['#22c55e', '#16a34a'] },
    purple: { fill: 'rgba(168, 85, 247, 0.15)', stroke: '#a855f7', gradient: ['#a855f7', '#7c3aed'] },
    amber: { fill: 'rgba(245, 158, 11, 0.15)', stroke: '#f59e0b', gradient: ['#f59e0b', '#d97706'] },
    red: { fill: 'rgba(239, 68, 68, 0.15)', stroke: '#ef4444', gradient: ['#ef4444', '#dc2626'] },
};

const VARIATION_COLORS = ['#3b82f6', '#22c55e', '#f59e0b', '#ef4444', '#a855f7', '#06b6d4'];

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

// SVG Sparkline Component
function Sparkline({ data, color = 'blue', width = 80, height = 24 }: {
    data: number[];
    color?: keyof typeof CHART_COLORS;
    width?: number;
    height?: number;
}) {
    if (data.length < 2) return null;

    const max = Math.max(...data, 1);
    const min = Math.min(...data, 0);
    const range = max - min || 1;

    const points = data.map((value, i) => {
        const x = (i / (data.length - 1)) * width;
        const y = height - ((value - min) / range) * height;
        return `${x},${y}`;
    }).join(' ');

    const areaPoints = `0,${height} ${points} ${width},${height}`;

    return (
        <svg width={width} height={height} className="overflow-visible">
            <defs>
                <linearGradient id={`sparkline-gradient-${color}`} x1="0%" y1="0%" x2="0%" y2="100%">
                    <stop offset="0%" stopColor={CHART_COLORS[color].stroke} stopOpacity="0.3" />
                    <stop offset="100%" stopColor={CHART_COLORS[color].stroke} stopOpacity="0" />
                </linearGradient>
            </defs>
            <polygon
                points={areaPoints}
                fill={`url(#sparkline-gradient-${color})`}
            />
            <polyline
                points={points}
                fill="none"
                stroke={CHART_COLORS[color].stroke}
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
            />
        </svg>
    );
}

// Area Chart Component
function AreaChart({ data, width = 600, height = 200, color = 'blue', showGrid = true, formatLabel }: {
    data: TimeSeriesPoint[];
    width?: number;
    height?: number;
    color?: keyof typeof CHART_COLORS;
    showGrid?: boolean;
    formatLabel?: (timestamp: string) => string;
}) {
    const padding = { top: 20, right: 20, bottom: 30, left: 50 };
    const chartWidth = width - padding.left - padding.right;
    const chartHeight = height - padding.top - padding.bottom;

    if (data.length < 2) {
        return (
            <div className="flex items-center justify-center h-full text-dark-text-muted text-sm">
                Not enough data points
            </div>
        );
    }

    const values = data.map(d => d.value);
    const max = Math.max(...values, 1);
    const min = 0;
    const range = max - min || 1;

    const getX = (i: number) => padding.left + (i / (data.length - 1)) * chartWidth;
    const getY = (value: number) => padding.top + chartHeight - ((value - min) / range) * chartHeight;

    const linePath = data.map((d, i) => `${i === 0 ? 'M' : 'L'} ${getX(i)} ${getY(d.value)}`).join(' ');
    const areaPath = `${linePath} L ${getX(data.length - 1)} ${padding.top + chartHeight} L ${padding.left} ${padding.top + chartHeight} Z`;

    // Y-axis labels
    const yTicks = [0, max * 0.25, max * 0.5, max * 0.75, max].map(v => Math.round(v));

    // X-axis labels (show 5 evenly distributed labels)
    const xLabelIndices = [0, Math.floor(data.length * 0.25), Math.floor(data.length * 0.5), Math.floor(data.length * 0.75), data.length - 1];

    return (
        <svg width="100%" height={height} viewBox={`0 0 ${width} ${height}`} className="overflow-visible">
            <defs>
                <linearGradient id={`area-gradient-${color}`} x1="0%" y1="0%" x2="0%" y2="100%">
                    <stop offset="0%" stopColor={CHART_COLORS[color].stroke} stopOpacity="0.3" />
                    <stop offset="100%" stopColor={CHART_COLORS[color].stroke} stopOpacity="0.02" />
                </linearGradient>
            </defs>

            {/* Grid lines */}
            {showGrid && yTicks.map((_, i) => (
                <line
                    key={i}
                    x1={padding.left}
                    y1={padding.top + (i / 4) * chartHeight}
                    x2={padding.left + chartWidth}
                    y2={padding.top + (i / 4) * chartHeight}
                    stroke="var(--border-subtle)"
                    strokeWidth="1"
                    strokeDasharray="4 4"
                    opacity="0.5"
                />
            ))}

            {/* Y-axis labels */}
            {yTicks.reverse().map((value, i) => (
                <text
                    key={i}
                    x={padding.left - 8}
                    y={padding.top + (i / 4) * chartHeight + 4}
                    textAnchor="end"
                    fill="var(--text-muted)"
                    fontSize="10"
                >
                    {formatNumber(value)}
                </text>
            ))}

            {/* X-axis labels */}
            {xLabelIndices.map((idx) => (
                <text
                    key={idx}
                    x={getX(idx)}
                    y={height - 8}
                    textAnchor="middle"
                    fill="var(--text-muted)"
                    fontSize="10"
                >
                    {formatLabel ? formatLabel(data[idx].timestamp) : new Date(data[idx].timestamp).toLocaleDateString()}
                </text>
            ))}

            {/* Area fill */}
            <path d={areaPath} fill={`url(#area-gradient-${color})`} />

            {/* Line */}
            <path
                d={linePath}
                fill="none"
                stroke={CHART_COLORS[color].stroke}
                strokeWidth="2"
                strokeLinecap="round"
                strokeLinejoin="round"
            />

            {/* Data points */}
            {data.map((d, i) => (
                <g key={i} className="group cursor-pointer">
                    <circle
                        cx={getX(i)}
                        cy={getY(d.value)}
                        r="4"
                        fill="var(--bg-secondary)"
                        stroke={CHART_COLORS[color].stroke}
                        strokeWidth="2"
                        className="opacity-0 group-hover:opacity-100 transition-opacity"
                    />
                    <title>{`${formatLabel ? formatLabel(d.timestamp) : d.timestamp}: ${d.value.toLocaleString()}`}</title>
                </g>
            ))}
        </svg>
    );
}

// Donut Chart Component
function DonutChart({ data, size = 120 }: {
    data: { label: string; value: number; color: string }[];
    size?: number;
}) {
    const total = data.reduce((sum, d) => sum + d.value, 0);
    if (total === 0) return null;

    const strokeWidth = 16;
    const radius = (size - strokeWidth) / 2;
    const circumference = 2 * Math.PI * radius;
    const center = size / 2;

    let currentAngle = -90;

    return (
        <svg width={size} height={size} className="transform -rotate-90">
            {data.map((segment, i) => {
                const percent = segment.value / total;
                const strokeDasharray = `${circumference * percent} ${circumference * (1 - percent)}`;
                const strokeDashoffset = -circumference * (currentAngle + 90) / 360;
                currentAngle += percent * 360;

                return (
                    <circle
                        key={i}
                        cx={center}
                        cy={center}
                        r={radius}
                        fill="none"
                        stroke={segment.color}
                        strokeWidth={strokeWidth}
                        strokeDasharray={strokeDasharray}
                        strokeDashoffset={strokeDashoffset}
                        className="transition-all duration-500"
                    />
                );
            })}
        </svg>
    );
}

// Stat Card with Sparkline
function MetricCard({ icon: Icon, label, value, change, sparklineData, color }: {
    icon: React.ElementType;
    label: string;
    value: number;
    change?: number;
    sparklineData?: number[];
    color: keyof typeof CHART_COLORS;
}) {
    const isPositive = change && change > 0;
    const TrendIcon = isPositive ? ArrowTrendingUpIcon : ArrowTrendingDownIcon;

    return (
        <Card className="p-5 relative overflow-hidden group hover:border-dark-border-medium transition-all">
            <div className="absolute top-0 right-0 w-32 h-32 -mr-8 -mt-8 opacity-5 group-hover:opacity-10 transition-opacity">
                <Icon className="w-full h-full" style={{ color: CHART_COLORS[color].stroke }} />
            </div>

            <div className="flex items-start justify-between mb-3">
                <div className={clsx("p-2.5 rounded-lg", `bg-${color === 'blue' ? 'accent-blue' : color === 'green' ? 'accent-green' : color === 'purple' ? 'accent-purple' : 'accent-amber'}/10`)}>
                    <Icon className="h-5 w-5" style={{ color: CHART_COLORS[color].stroke }} />
                </div>
                {sparklineData && sparklineData.length > 1 && (
                    <Sparkline data={sparklineData} color={color} />
                )}
            </div>

            <p className="text-xs font-medium text-dark-text-muted uppercase tracking-wider mb-1">{label}</p>
            <div className="flex items-baseline gap-2">
                <p className="text-3xl font-bold text-dark-text-primary font-mono tracking-tight">
                    {formatNumber(value)}
                </p>
                {change !== undefined && (
                    <span className={clsx(
                        'inline-flex items-center gap-0.5 text-xs font-medium',
                        isPositive ? 'text-accent-green' : 'text-accent-red'
                    )}>
                        <TrendIcon className="h-3 w-3" />
                        {Math.abs(change).toFixed(1)}%
                    </span>
                )}
            </div>
        </Card>
    );
}

// Flag Usage Row
function FlagUsageRow({ flag, rank, onSelect, isSelected }: {
    flag: FlagUsage;
    rank: number;
    onSelect: () => void;
    isSelected: boolean;
}) {
    const total = flag.evaluations;
    const variationEntries = Object.entries(flag.variationCounts || {});

    return (
        <div
            onClick={onSelect}
            className={clsx(
                'p-4 cursor-pointer transition-all border-l-2',
                isSelected
                    ? 'bg-accent-blue/10 border-l-accent-blue'
                    : 'border-l-transparent hover:bg-dark-bg-tertiary hover:border-l-dark-border-medium'
            )}
        >
            <div className="flex items-center gap-3 mb-2">
                <span className="text-xs font-bold text-dark-text-muted w-5">#{rank}</span>
                <div className="flex-1 min-w-0">
                    <h4 className="font-medium text-dark-text-primary truncate">{flag.flagName}</h4>
                    <p className="text-xs text-dark-text-muted font-mono truncate">{flag.flagKey}</p>
                </div>
                <div className="text-right">
                    <p className="text-lg font-bold text-dark-text-primary font-mono">{formatNumber(flag.evaluations)}</p>
                    <p className="text-xxs text-dark-text-muted">evaluations</p>
                </div>
            </div>

            {/* Variation bar */}
            {variationEntries.length > 0 && total > 0 && (
                <div className="ml-8">
                    <div className="flex h-1.5 rounded-full overflow-hidden bg-dark-bg-tertiary">
                        {variationEntries.map(([value, count], i) => (
                            <div
                                key={value}
                                style={{
                                    width: `${(count / total) * 100}%`,
                                    backgroundColor: VARIATION_COLORS[i % VARIATION_COLORS.length]
                                }}
                                title={`${value}: ${formatPercent(count, total)}`}
                            />
                        ))}
                    </div>
                </div>
            )}
        </div>
    );
}

// Flag Detail Panel
function FlagDetailPanel({ flag, stats, timeSeries, period, loading, onClose }: {
    flag: FlagUsage;
    stats: FlagStats | null;
    timeSeries: TimeSeriesPoint[];
    period: TimePeriod;
    loading: boolean;
    onClose: () => void;
}) {
    const formatTime = (timestamp: string) => {
        const date = new Date(timestamp);
        if (period === '1h' || period === '24h') {
            return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
        }
        return date.toLocaleDateString([], { month: 'short', day: 'numeric' });
    };

    const variationData = useMemo(() => {
        if (!stats?.variationCounts) return [];
        return Object.entries(stats.variationCounts)
            .sort((a, b) => b[1] - a[1])
            .map(([label, value], i) => ({
                label: String(label),
                value,
                color: VARIATION_COLORS[i % VARIATION_COLORS.length]
            }));
    }, [stats]);

    const reasonLabels: Record<string, string> = {
        rule_match: 'Rule Match',
        default: 'Default',
        rollout: 'Rollout',
        disabled: 'Disabled',
    };

    if (loading) {
        return (
            <div className="flex items-center justify-center py-20">
                <ArrowPathIcon className="h-8 w-8 text-accent-blue animate-spin" />
            </div>
        );
    }

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex items-start justify-between">
                <div>
                    <h2 className="text-xl font-bold text-dark-text-primary">{flag.flagName}</h2>
                    <p className="text-sm text-dark-text-muted font-mono">{flag.flagKey}</p>
                </div>
                <button onClick={onClose} className="p-1.5 hover:bg-dark-bg-tertiary rounded-md transition-colors">
                    <XMarkIcon className="h-5 w-5 text-dark-text-muted" />
                </button>
            </div>

            {/* Stats */}
            <div className="grid grid-cols-2 gap-4">
                <div className="p-4 bg-dark-bg-tertiary rounded-lg border border-dark-border-subtle">
                    <p className="text-3xl font-bold text-dark-text-primary font-mono">
                        {formatNumber(stats?.totalEvaluations ?? 0)}
                    </p>
                    <p className="text-xs text-dark-text-muted mt-1">Total Evaluations</p>
                </div>
                <div className="p-4 bg-dark-bg-tertiary rounded-lg border border-dark-border-subtle">
                    <p className="text-3xl font-bold text-dark-text-primary font-mono">
                        {formatNumber(stats?.uniqueUsers ?? 0)}
                    </p>
                    <p className="text-xs text-dark-text-muted mt-1">Unique Users</p>
                </div>
            </div>

            {/* Time Series Chart */}
            {timeSeries.length > 0 && (
                <div className="p-4 bg-dark-bg-tertiary rounded-lg border border-dark-border-subtle">
                    <h3 className="text-sm font-medium text-dark-text-primary mb-4">Evaluations Over Time</h3>
                    <AreaChart
                        data={timeSeries}
                        height={160}
                        color="blue"
                        formatLabel={formatTime}
                    />
                </div>
            )}

            {/* Variation Distribution */}
            {variationData.length > 0 && (
                <div className="p-4 bg-dark-bg-tertiary rounded-lg border border-dark-border-subtle">
                    <h3 className="text-sm font-medium text-dark-text-primary mb-4">Variation Distribution</h3>
                    <div className="flex items-center gap-6">
                        <DonutChart data={variationData} size={100} />
                        <div className="flex-1 space-y-2">
                            {variationData.map((v, i) => (
                                <div key={i} className="flex items-center justify-between">
                                    <div className="flex items-center gap-2">
                                        <div className="w-3 h-3 rounded-full" style={{ backgroundColor: v.color }} />
                                        <span className="text-sm text-dark-text-secondary font-mono">{v.label}</span>
                                    </div>
                                    <span className="text-sm font-medium text-dark-text-primary">
                                        {formatPercent(v.value, stats?.totalEvaluations ?? 0)}
                                    </span>
                                </div>
                            ))}
                        </div>
                    </div>
                </div>
            )}

            {/* Evaluation Reasons */}
            {stats?.reasonCounts && Object.keys(stats.reasonCounts).length > 0 && (
                <div className="p-4 bg-dark-bg-tertiary rounded-lg border border-dark-border-subtle">
                    <h3 className="text-sm font-medium text-dark-text-primary mb-4">Evaluation Reasons</h3>
                    <div className="space-y-3">
                        {Object.entries(stats.reasonCounts)
                            .sort((a, b) => b[1] - a[1])
                            .map(([reason, count]) => {
                                const percent = stats.totalEvaluations > 0 ? (count / stats.totalEvaluations) * 100 : 0;
                                return (
                                    <div key={reason}>
                                        <div className="flex items-center justify-between mb-1">
                                            <span className="text-sm text-dark-text-secondary">{reasonLabels[reason] || reason}</span>
                                            <span className="text-sm font-medium text-dark-text-primary">{percent.toFixed(1)}%</span>
                                        </div>
                                        <div className="h-2 bg-dark-bg-secondary rounded-full overflow-hidden">
                                            <div
                                                className="h-full bg-accent-blue rounded-full transition-all duration-500"
                                                style={{ width: `${percent}%` }}
                                            />
                                        </div>
                                    </div>
                                );
                            })}
                    </div>
                </div>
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

    // Generate mock sparkline data for demo
    const sparklineData = useMemo(() => ({
        evaluations: Array.from({ length: 12 }, () => Math.random() * 1000 + 500),
        users: Array.from({ length: 12 }, () => Math.random() * 200 + 100),
        flags: Array.from({ length: 12 }, () => Math.random() * 10 + 20),
    }), []);

    const fetchAnalytics = useCallback(async () => {
        if (!selectedProject || !selectedEnvironment) return;

        setLoading(true);

        try {
            const { startTime, endTime } = getTimeRange(period);
            const summaryData = await analytics.getProjectSummary(selectedProject.id, selectedEnvironment.id, startTime, endTime);

            setSummary(summaryData);
            setFlags(summaryData.topFlags ?? []);
        } catch (err) {
            console.error('Failed to fetch analytics:', err);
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
                <ArrowPathIcon className="h-8 w-8 text-accent-blue animate-spin" />
            </div>
        );
    }

    if (!selectedProject) {
        return (
            <div className="text-center py-16">
                <div className="mx-auto h-16 w-16 rounded-full bg-dark-bg-tertiary flex items-center justify-center mb-4">
                    <ChartBarIcon className="h-8 w-8 text-dark-text-muted" />
                </div>
                <h2 className="text-xl font-bold text-dark-text-primary">No project selected</h2>
                <p className="mt-2 text-sm text-dark-text-muted">Please select a project to view analytics.</p>
            </div>
        );
    }

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight text-dark-text-primary font-mono">Analytics</h1>
                    <p className="mt-1 text-sm text-dark-text-secondary">
                        Flag evaluation metrics for {selectedProject.name}
                    </p>
                </div>
                <div className="flex items-center gap-3">
                    <select
                        value={selectedEnvironment?.id ?? ''}
                        onChange={(e) => selectEnvironment(e.target.value)}
                        className="h-9 px-3 text-sm border border-dark-border-subtle rounded-md bg-dark-bg-tertiary text-dark-text-primary focus:outline-none focus:border-dark-border-focus"
                    >
                        {environments.map((env) => (
                            <option key={env.id} value={env.id}>
                                {env.name}
                            </option>
                        ))}
                    </select>

                    <Button variant="ghost" size="sm" onClick={fetchAnalytics} disabled={loading}>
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
                                        ? "bg-accent-blue text-white"
                                        : "text-dark-text-muted hover:text-dark-text-primary"
                                )}
                            >
                                {PERIOD_CONFIG[p].shortLabel}
                            </button>
                        ))}
                    </div>
                </div>
            </div>

            {/* Metric Cards */}
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                <MetricCard
                    icon={ChartBarIcon}
                    label="Total Evaluations"
                    value={summary?.totalEvaluations ?? 0}
                    change={12.5}
                    sparklineData={sparklineData.evaluations}
                    color="blue"
                />
                <MetricCard
                    icon={UsersIcon}
                    label="Unique Users"
                    value={summary?.uniqueUsers ?? 0}
                    change={8.2}
                    sparklineData={sparklineData.users}
                    color="purple"
                />
                <MetricCard
                    icon={FlagIcon}
                    label="Active Flags"
                    value={summary?.activeFlags ?? 0}
                    sparklineData={sparklineData.flags}
                    color="green"
                />
                <MetricCard
                    icon={ChartBarIcon}
                    label="Avg per Flag"
                    value={summary && summary.activeFlags > 0 ? Math.round(summary.totalEvaluations / summary.activeFlags) : 0}
                    color="amber"
                />
            </div>

            {/* Main Content */}
            <div className="grid grid-cols-1 lg:grid-cols-5 gap-6">
                {/* Flags List */}
                <Card className="lg:col-span-2 overflow-hidden">
                    <div className="px-4 py-3 border-b border-dark-border-subtle bg-dark-bg-tertiary/50">
                        <h2 className="font-medium text-dark-text-primary">Top Flags</h2>
                        <p className="text-xs text-dark-text-muted">{PERIOD_CONFIG[period].label}</p>
                    </div>
                    <div className="max-h-[520px] overflow-y-auto divide-y divide-dark-border-subtle">
                        {loading ? (
                            <div className="flex items-center justify-center py-16">
                                <ArrowPathIcon className="h-6 w-6 text-accent-blue animate-spin" />
                            </div>
                        ) : flags.length > 0 ? (
                            flags.map((flag, i) => (
                                <FlagUsageRow
                                    key={flag.flagId}
                                    flag={flag}
                                    rank={i + 1}
                                    onSelect={() => setSelectedFlag(flag)}
                                    isSelected={selectedFlag?.flagId === flag.flagId}
                                />
                            ))
                        ) : (
                            <div className="text-center py-16 text-dark-text-muted">
                                <FlagIcon className="h-10 w-10 mx-auto mb-3 opacity-30" />
                                <p className="font-medium">No evaluations yet</p>
                                <p className="text-sm mt-1">Flag evaluations will appear here</p>
                            </div>
                        )}
                    </div>
                </Card>

                {/* Detail Panel */}
                <Card className="lg:col-span-3 p-6">
                    {selectedFlag ? (
                        <FlagDetailPanel
                            flag={selectedFlag}
                            stats={selectedFlagStats}
                            timeSeries={selectedFlagTimeSeries}
                            period={period}
                            loading={detailLoading}
                            onClose={() => setSelectedFlag(null)}
                        />
                    ) : (
                        <div className="flex flex-col items-center justify-center h-full py-16">
                            <div className="h-16 w-16 rounded-full bg-gradient-to-br from-accent-blue/20 to-accent-purple/20 flex items-center justify-center mb-4">
                                <ChartBarIcon className="h-8 w-8 text-accent-blue" />
                            </div>
                            <h3 className="text-lg font-medium text-dark-text-primary">Select a Flag</h3>
                            <p className="text-sm text-dark-text-muted text-center mt-2 max-w-sm">
                                Click on a flag from the list to see detailed analytics including variation distribution, evaluation reasons, and trends over time.
                            </p>
                        </div>
                    )}
                </Card>
            </div>
        </div>
    );
}
