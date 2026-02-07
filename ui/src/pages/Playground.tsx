import { useState, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { BeakerIcon, Squares2X2Icon, UsersIcon, AdjustmentsHorizontalIcon, MagnifyingGlassIcon } from '@heroicons/react/24/outline';
import { flags, segments } from '../services/api';
import { Flag, Segment } from '../types';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import EvaluationModal from '../components/EvaluationModal';
import { clsx } from 'clsx';
import { useProject } from '../contexts/ProjectContext';

export default function Playground() {
    const { selectedProject, environments, selectedEnvironment, selectEnvironment, loading: projectLoading } = useProject();
    const [filter, setFilter] = useState('');
    const [tab, setTab] = useState<'flags' | 'segments'>('flags');
    const [flagList, setFlagList] = useState<Flag[]>([]);
    const [segmentList, setSegmentList] = useState<Segment[]>([]);
    const [loading, setLoading] = useState(true);

    const [testingTarget, setTestingTarget] = useState<{
        type: 'flag' | 'segment';
        id: string;
        name: string;
    } | null>(null);

    const [searchParams] = useSearchParams();

    useEffect(() => {
        const paramFlag = searchParams.get('flag');
        if (paramFlag && flagList.length > 0) {
            const f = flagList.find(f => f.id === paramFlag);
            if (f) {
                setTab('flags');
                setTestingTarget({ type: 'flag', id: f.id, name: f.name });
            }
        }
    }, [searchParams, flagList]);

    useEffect(() => {
        if (!selectedProject) {
            setFlagList([]);
            setSegmentList([]);
            setLoading(false);
            return;
        }

        const loadData = async () => {
            setLoading(true);
            try {
                const [flagData, segmentData] = await Promise.all([
                    flags.list(selectedProject.id),
                    segments.list(selectedProject.id),
                ]);
                setFlagList(flagData || []);
                setSegmentList(segmentData || []);
            } catch (error) {
                console.error('Failed to load project data:', error);
            } finally {
                setLoading(false);
            }
        };
        loadData();
    }, [selectedProject]);

    const filteredFlags = flagList.filter(f =>
        f.name.toLowerCase().includes(filter.toLowerCase()) ||
        f.key.toLowerCase().includes(filter.toLowerCase())
    );

    const filteredSegments = segmentList.filter(s =>
        s.name.toLowerCase().includes(filter.toLowerCase()) ||
        s.key.toLowerCase().includes(filter.toLowerCase())
    );

    return (
        <div className="space-y-6">
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-bold tracking-tight text-dark-text-primary font-mono">Evaluation Playground</h1>
                    <p className="mt-1 text-sm text-dark-text-secondary">
                        Experiment with targeting rules and test your configurations with sample data.
                    </p>
                </div>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-4 gap-6">
                {/* Sidebar Controls */}
                <Card className="lg:col-span-1 p-4 space-y-6 h-fit">
                    <div>
                        <label className="block text-xs font-medium text-dark-text-muted uppercase tracking-wider mb-2">Current Project</label>
                        <div className="px-3 py-2 bg-dark-bg-tertiary rounded-md border border-dark-border-subtle">
                            <span className="text-sm font-medium text-dark-text-primary">{selectedProject?.name || 'No project selected'}</span>
                        </div>
                    </div>

                    <div>
                        <label className="block text-xs font-medium text-dark-text-muted uppercase tracking-wider mb-2">Environment</label>
                        {environments.length > 0 ? (
                            <div className="flex flex-wrap gap-2">
                                {environments.map((e) => (
                                    <button
                                        key={e.id}
                                        onClick={() => selectEnvironment(e.id)}
                                        className={clsx(
                                            "flex items-center gap-2 px-3 py-1.5 text-xs font-medium rounded-md transition-colors",
                                            selectedEnvironment?.id === e.id
                                                ? "bg-dark-bg-secondary text-dark-text-primary ring-1 ring-accent-blue/30"
                                                : "bg-dark-bg-tertiary text-dark-text-muted hover:text-dark-text-secondary"
                                        )}
                                    >
                                        <span
                                            className="w-2 h-2 rounded-full"
                                            style={{ backgroundColor: e.color }}
                                        />
                                        {e.name}
                                    </button>
                                ))}
                            </div>
                        ) : (
                            <p className="text-sm text-dark-text-muted italic">No environments available</p>
                        )}
                    </div>

                    <div className="pt-4 border-t border-dark-border-subtle">
                        <p className="text-xs text-dark-text-muted">
                            Select a flag or segment below to test evaluation with a custom context.
                        </p>
                    </div>
                </Card>

                {/* Main Selection Area */}
                <div className="lg:col-span-3 space-y-4">
                    <div className="flex items-center gap-1 bg-dark-bg-tertiary p-1 rounded-md border border-dark-border-subtle">
                        <button
                            onClick={() => setTab('flags')}
                            className={clsx(
                                "flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded transition-all",
                                tab === 'flags' ? "bg-dark-bg-secondary text-dark-text-primary" : "text-dark-text-muted hover:text-dark-text-secondary"
                            )}
                        >
                            <Squares2X2Icon className="h-4 w-4" />
                            Feature Flags
                        </button>
                        <button
                            onClick={() => setTab('segments')}
                            className={clsx(
                                "flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded transition-all",
                                tab === 'segments' ? "bg-dark-bg-secondary text-dark-text-primary" : "text-dark-text-muted hover:text-dark-text-secondary"
                            )}
                        >
                            <UsersIcon className="h-4 w-4" />
                            Segments
                        </button>
                    </div>

                    <div className="relative">
                        <MagnifyingGlassIcon className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-dark-text-muted" />
                        <input
                            type="text"
                            placeholder={`Search ${tab}...`}
                            value={filter}
                            onChange={(e) => setFilter(e.target.value)}
                            className="block w-full h-10 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary pl-10 pr-3 text-sm text-dark-text-primary placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                        />
                    </div>

                    {projectLoading || loading ? (
                        <div className="flex items-center justify-center h-64">
                            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-accent-blue" />
                        </div>
                    ) : (
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                            {tab === 'flags' ? (
                                filteredFlags.map((flag) => (
                                    <Card
                                        key={flag.id}
                                        className="p-4 hover:border-accent-blue/30 transition-colors cursor-pointer group"
                                        onClick={() => setTestingTarget({ type: 'flag', id: flag.id, name: flag.name })}
                                    >
                                        <div className="flex items-center justify-between mb-2">
                                            <div className="flex items-center gap-2">
                                                <span className="text-sm font-medium text-dark-text-primary">{flag.name}</span>
                                                <Badge variant="neutral" size="sm" className="font-mono">{flag.key}</Badge>
                                            </div>
                                            <BeakerIcon className="h-5 w-5 text-dark-text-muted group-hover:text-accent-purple transition-colors" />
                                        </div>
                                        <p className="text-xs text-dark-text-muted line-clamp-2 h-8">{flag.description || 'No description provided.'}</p>
                                        <div className="mt-4 pt-4 border-t border-dark-border-subtle flex items-center justify-between">
                                            <div className="flex items-center gap-1">
                                                <AdjustmentsHorizontalIcon className="h-3 w-3 text-dark-text-muted" />
                                                <span className="text-[10px] text-dark-text-muted font-medium">Click to evaluate</span>
                                            </div>
                                            <Badge variant="neutral" size="sm" className="font-mono uppercase">{flag.type}</Badge>
                                        </div>
                                    </Card>
                                ))
                            ) : (
                                filteredSegments.map((segment) => (
                                    <Card
                                        key={segment.id}
                                        className="p-4 hover:border-accent-purple/30 transition-colors cursor-pointer group"
                                        onClick={() => setTestingTarget({ type: 'segment', id: segment.id, name: segment.name })}
                                    >
                                        <div className="flex items-center justify-between mb-2">
                                            <div className="flex items-center gap-2">
                                                <span className="text-sm font-medium text-dark-text-primary">{segment.name}</span>
                                                <Badge variant="neutral" size="sm" className="font-mono">{segment.key}</Badge>
                                            </div>
                                            <BeakerIcon className="h-5 w-5 text-dark-text-muted group-hover:text-accent-purple transition-colors" />
                                        </div>
                                        <p className="text-xs text-dark-text-muted line-clamp-2 h-8">{segment.description || 'No description provided.'}</p>
                                        <div className="mt-4 pt-4 border-t border-dark-border-subtle flex items-center justify-between">
                                            <div className="flex items-center gap-1">
                                                <AdjustmentsHorizontalIcon className="h-3 w-3 text-dark-text-muted" />
                                                <span className="text-[10px] text-dark-text-muted font-medium">Click to evaluate</span>
                                            </div>
                                            <Badge variant="neutral" size="sm">{(segment.rules || []).length} Rules</Badge>
                                        </div>
                                    </Card>
                                ))
                            )}

                            {(tab === 'flags' ? filteredFlags : filteredSegments).length === 0 && (
                                <div className="col-span-full py-12 text-center">
                                    <div className="mx-auto h-12 w-12 rounded-full bg-dark-bg-tertiary flex items-center justify-center mb-4">
                                        <MagnifyingGlassIcon className="h-6 w-6 text-dark-text-muted" />
                                    </div>
                                    <p className="text-dark-text-muted">No {tab} found matching your filter.</p>
                                </div>
                            )}
                        </div>
                    )}
                </div>
            </div>

            {testingTarget && (
                <EvaluationModal
                    isOpen={!!testingTarget}
                    onClose={() => setTestingTarget(null)}
                    target={{
                        ...testingTarget,
                        envId: selectedEnvironment?.id
                    }}
                />
            )}
        </div>
    );
}
