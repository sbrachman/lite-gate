import { useState } from 'react';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import {
    ArrowTrendingUpIcon,
    ArrowTrendingDownIcon,
    ExclamationCircleIcon,
    CheckCircleIcon
} from '@heroicons/react/24/outline';
import { clsx } from 'clsx';

// Mock Data
const MOCK_STATS = [
    { name: 'Total Evaluations', value: '2.4M', change: '+12%', trend: 'up', period: 'last 24h' },
    { name: 'Avg. Latency (p99)', value: '4.2ms', change: '-0.3ms', trend: 'down', period: 'last 24h' },
    { name: 'Error Rate', value: '0.01%', change: '+0.002%', trend: 'up', period: 'last 24h' },
    { name: 'Active Flags', value: '142', change: '+3', trend: 'up', period: 'since yesterday' },
];

const MOCK_TOP_FLAGS = [
    { id: '1', key: 'new-checkout-flow', name: 'New Checkout Flow', evals: '850K', env: 'Production', status: 'active' },
    { id: '2', key: 'beta-search-v2', name: 'Beta Search Algorithm', evals: '420K', env: 'Production', status: 'active' },
    { id: '3', key: 'maintenance-mode', name: 'Maintenance Mode', evals: '1.2K', env: 'Production', status: 'inactive' },
    { id: '4', key: 'holiday-promo-banner', name: 'Holiday Banner', evals: '310K', env: 'Production', status: 'active' },
    { id: '5', key: 'gdpr-consent-popup', name: 'GDPR Consent', evals: '120K', env: 'Staging', status: 'active' },
];

const MOCK_HOURLY_DATA = Array.from({ length: 24 }, (_, i) => ({
    hour: i,
    hits: Math.floor(Math.random() * 50000) + 10000,
    errors: Math.floor(Math.random() * 500),
}));

export default function Insights() {
    const [period, setPeriod] = useState('24h');
    const maxHits = Math.max(...MOCK_HOURLY_DATA.map(d => d.hits));

    return (
        <div className="space-y-6">
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight text-gray-900">Insights & Analytics</h1>
                    <p className="mt-1 text-sm text-gray-500">
                        Monitor feature flag usage, performance, and evaluation metrics.
                    </p>
                </div>
                <div className="flex bg-white rounded-md shadow-sm border border-gray-200 p-1">
                    {['1h', '24h', '7d', '30d'].map((p) => (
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

            {/* Stats Grid */}
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
                {MOCK_STATS.map((stat) => (
                    <Card key={stat.name} className="p-4 bg-white hover:bg-gray-50 transition-colors">
                        <div className="flex items-start justify-between">
                            <div>
                                <p className="text-sm font-medium text-gray-500">{stat.name}</p>
                                <p className="mt-1 text-2xl font-bold text-gray-900">{stat.value}</p>
                            </div>
                            <span className={clsx(
                                "inline-flex items-center px-2 py-0.5 rounded text-xs font-medium",
                                stat.trend === 'up' && stat.name !== 'Error Rate' ? "bg-green-100 text-green-800" :
                                    stat.trend === 'down' && stat.name === 'Avg. Latency (p99)' ? "bg-green-100 text-green-800" :
                                        "bg-red-100 text-red-800"
                            )}>
                                {stat.trend === 'up' ? <ArrowTrendingUpIcon className="h-3 w-3 mr-1" /> : <ArrowTrendingDownIcon className="h-3 w-3 mr-1" />}
                                {stat.change}
                            </span>
                        </div>
                        <p className="mt-2 text-xs text-gray-400">vs. previous {stat.period}</p>
                    </Card>
                ))}
            </div>

            {/* Charts Section */}
            <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
                {/* Main Chart */}
                <Card className="lg:col-span-2 p-6">
                    <div className="flex items-center justify-between mb-6">
                        <h2 className="text-lg font-semibold text-gray-900">Request Volume (24h)</h2>
                        <div className="flex items-center gap-2">
                            <div className="flex items-center gap-1.5">
                                <div className="w-2.5 h-2.5 rounded-full bg-primary-500" />
                                <span className="text-xs text-gray-500">Success</span>
                            </div>
                            <div className="flex items-center gap-1.5">
                                <div className="w-2.5 h-2.5 rounded-full bg-red-400" />
                                <span className="text-xs text-gray-500">Error</span>
                            </div>
                        </div>
                    </div>

                    <div className="h-64 flex items-end gap-1">
                        {MOCK_HOURLY_DATA.map((d, i) => (
                            <div key={i} className="flex-1 flex flex-col justify-end gap-1 h-full group relative">
                                {/* Tooltip */}
                                <div className="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 hidden group-hover:block z-10">
                                    <div className="bg-gray-900 text-white text-xs rounded px-2 py-1 whitespace-nowrap">
                                        {d.hour}:00 - {d.hits.toLocaleString()} hits
                                    </div>
                                </div>
                                {/* Bar Stack */}
                                <div
                                    className="w-full bg-red-400 rounded-t-sm opacity-80"
                                    style={{ height: `${(d.errors / maxHits) * 100}%` }}
                                />
                                <div
                                    className="w-full bg-primary-500 rounded-sm opacity-90 hover:opacity-100 transition-opacity"
                                    style={{ height: `${(d.hits / maxHits) * 100}%` }}
                                />
                            </div>
                        ))}
                    </div>
                    <div className="flex justify-between mt-2 text-xs text-gray-400 border-t border-gray-100 pt-2">
                        <span>00:00</span>
                        <span>06:00</span>
                        <span>12:00</span>
                        <span>18:00</span>
                        <span>23:59</span>
                    </div>
                </Card>

                {/* Top Flags Table (Mock) */}
                <Card className="p-0 overflow-hidden">
                    <div className="px-6 py-4 border-b border-gray-100">
                        <h2 className="text-lg font-semibold text-gray-900">Top Active Flags</h2>
                    </div>
                    <div className="overflow-x-auto">
                        <table className="min-w-full divide-y divide-gray-200">
                            <thead className="bg-gray-50">
                                <tr>
                                    <th className="px-4 py-2 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">Flag</th>
                                    <th className="px-4 py-2 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">Requests (24h)</th>
                                </tr>
                            </thead>
                            <tbody className="bg-white divide-y divide-gray-200">
                                {MOCK_TOP_FLAGS.map((flag) => (
                                    <tr key={flag.id} className="hover:bg-gray-50">
                                        <td className="px-4 py-3 whitespace-nowrap">
                                            <span className="block text-sm font-medium text-gray-900">{flag.name}</span>
                                            <span className="block text-xs text-gray-500 font-mono">{flag.key}</span>
                                        </td>
                                        <td className="px-4 py-3 whitespace-nowrap text-right text-sm text-gray-700">
                                            {flag.evals}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    <div className="px-6 py-3 border-t border-gray-100 bg-gray-50 text-center">
                        <button className="text-sm font-medium text-primary-600 hover:text-primary-700">
                            View Full Report
                        </button>
                    </div>
                </Card>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                <Card className="p-6">
                    <h3 className="text-base font-semibold text-gray-900 mb-4">Environment Health</h3>
                    <div className="space-y-4">
                        {['Production', 'Staging', 'Development'].map((env) => (
                            <div key={env} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                                <div className="flex items-center gap-3">
                                    <div className={clsx("w-2 h-2 rounded-full", env === 'Production' ? "bg-green-500" : "bg-gray-400")} />
                                    <span className="text-sm font-medium text-gray-700">{env}</span>
                                </div>
                                <Badge variant={env === 'Production' ? 'success' : 'neutral'} className="text-xs">
                                    {env === 'Production' ? '99.99% Uptime' : 'Healthy'}
                                </Badge>
                            </div>
                        ))}
                    </div>
                </Card>

                <Card className="p-6">
                    <h3 className="text-base font-semibold text-gray-900 mb-4">System Alerts</h3>
                    <div className="space-y-3">
                        <div className="flex gap-3 p-3 bg-red-50 border border-red-100 rounded-lg">
                            <ExclamationCircleIcon className="h-5 w-5 text-red-600 flex-shrink-0" />
                            <div>
                                <p className="text-sm font-medium text-red-900">High Latency Detected</p>
                                <p className="text-xs text-red-600 mt-1">p99 latency exceeded 50ms in eu-west-1 region for 5 minutes.</p>
                            </div>
                        </div>
                        <div className="flex gap-3 p-3 bg-green-50 border border-green-100 rounded-lg">
                            <CheckCircleIcon className="h-5 w-5 text-green-600 flex-shrink-0" />
                            <div>
                                <p className="text-sm font-medium text-green-900">Scheduled Change Completed</p>
                                <p className="text-xs text-green-600 mt-1">Flag 'holiday-promo-banner' was automatically disabled.</p>
                            </div>
                        </div>
                    </div>
                </Card>
            </div>
        </div>
    );
}
