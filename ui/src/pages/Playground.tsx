import { useState, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { BeakerIcon, Squares2X2Icon, UsersIcon, AdjustmentsHorizontalIcon, MagnifyingGlassIcon } from '@heroicons/react/24/outline';
import { projects, environments, flags, segments } from '../services/api';
import { Project, Environment, Flag, Segment } from '../types';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import EvaluationModal from '../components/EvaluationModal';
import { clsx } from 'clsx';

export default function Playground() {
    const [projectList, setProjectList] = useState<Project[]>([]);
    const [selectedProject, setSelectedProject] = useState<string | null>(null);
    const [envList, setEnvList] = useState<Environment[]>([]);
    const [selectedEnv, setSelectedEnv] = useState<string | null>(null);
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
        const loadProjects = async () => {
            try {
                const data = await projects.list();
                setProjectList(data || []);

                // Prioritize URL param, then data[0], then null
                const paramProject = searchParams.get('project');
                if (paramProject && data?.find(p => p.id === paramProject)) {
                    setSelectedProject(paramProject);
                } else if (data && data.length > 0) {
                    setSelectedProject(data[0].id);
                }
            } catch (error) {
                console.error('Failed to load projects:', error);
            } finally {
                setLoading(false);
            }
        };
        loadProjects();
    }, [searchParams]);

    useEffect(() => {
        if (!selectedProject) return;

        const loadData = async () => {
            try {
                const [envData, flagData, segmentData] = await Promise.all([
                    environments.list(selectedProject),
                    flags.list(selectedProject),
                    segments.list(selectedProject),
                ]);
                setEnvList(envData || []);
                setFlagList(flagData || []);
                setSegmentList(segmentData || []);

                // Hnadle Environment selection
                const paramEnv = searchParams.get('env');
                if (paramEnv && envData?.find(e => e.id === paramEnv)) {
                    setSelectedEnv(paramEnv);
                } else if (envData && envData.length > 0) {
                    // Only default if not already set (though this runs on project change)
                    setSelectedEnv(envData[0].id);
                }

                // Handle Flag/Segment pre-selection
                const paramFlag = searchParams.get('flag');
                if (paramFlag && flagData?.find(f => f.id === paramFlag)) {
                    setTab('flags');
                    // We need the name for testingTarget, find it
                    const f = flagData.find(f => f.id === paramFlag);
                    if (f) setTestingTarget({ type: 'flag', id: f.id, name: f.name });
                }
            } catch (error) {
                console.error('Failed to load project data:', error);
            }
        };
        loadData();
    }, [selectedProject, searchParams]);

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
                    <h1 className="text-2xl font-bold tracking-tight text-gray-900">Evaluation Playground</h1>
                    <p className="mt-1 text-sm text-gray-500">
                        Experiment with targeting rules and test your configurations with sample data.
                    </p>
                </div>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-4 gap-6">
                {/* Sidebar Controls */}
                <Card className="lg:col-span-1 p-4 space-y-6 h-fit">
                    <div>
                        <label className="block text-xs font-bold text-gray-400 uppercase tracking-wider mb-2">Project</label>
                        <select
                            value={selectedProject || ''}
                            onChange={(e) => setSelectedProject(e.target.value)}
                            className="block w-full rounded-md border-0 py-1.5 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-primary-600 sm:text-sm"
                        >
                            {projectList.map((p) => (
                                <option key={p.id} value={p.id}>{p.name}</option>
                            ))}
                        </select>
                    </div>

                    <div>
                        <label className="block text-xs font-bold text-gray-400 uppercase tracking-wider mb-2">Environment</label>
                        <select
                            value={selectedEnv || ''}
                            onChange={(e) => setSelectedEnv(e.target.value)}
                            className="block w-full rounded-md border-0 py-1.5 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-primary-600 sm:text-sm"
                        >
                            {envList.map((e) => (
                                <option key={e.id} value={e.id}>{e.name}</option>
                            ))}
                        </select>
                    </div>

                    <div className="pt-4 border-t border-gray-100">
                        <p className="text-xs text-gray-500 italic">
                            Select a project and environment to see available flags and segments for testing.
                        </p>
                    </div>
                </Card>

                {/* Main Selection Area */}
                <div className="lg:col-span-3 space-y-4">
                    <div className="flex items-center gap-4 bg-white p-1 rounded-lg shadow-sm border border-gray-200">
                        <button
                            onClick={() => setTab('flags')}
                            className={clsx(
                                "flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded-md transition-all",
                                tab === 'flags' ? "bg-primary-50 text-primary-600 shadow-sm" : "text-gray-500 hover:text-gray-700"
                            )}
                        >
                            <Squares2X2Icon className="h-4 w-4" />
                            Feature Flags
                        </button>
                        <button
                            onClick={() => setTab('segments')}
                            className={clsx(
                                "flex-1 flex items-center justify-center gap-2 py-2 text-sm font-medium rounded-md transition-all",
                                tab === 'segments' ? "bg-primary-50 text-primary-600 shadow-sm" : "text-gray-500 hover:text-gray-700"
                            )}
                        >
                            <UsersIcon className="h-4 w-4" />
                            Segments
                        </button>
                    </div>

                    <div className="relative">
                        <MagnifyingGlassIcon className="absolute left-3 top-1/2 -translate-y-1/2 h-5 w-5 text-gray-400" />
                        <input
                            type="text"
                            placeholder={`Search ${tab}...`}
                            value={filter}
                            onChange={(e) => setFilter(e.target.value)}
                            className="block w-full rounded-md border-0 py-2.5 pl-10 pr-3 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-primary-600 sm:text-sm shadow-sm"
                        />
                    </div>

                    {loading ? (
                        <div className="flex items-center justify-center h-64">
                            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600" />
                        </div>
                    ) : (
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                            {tab === 'flags' ? (
                                filteredFlags.map((flag) => (
                                    <Card key={flag.id} className="p-4 hover:border-primary-300 transition-colors cursor-pointer group" onClick={() => setTestingTarget({ type: 'flag', id: flag.id, name: flag.name })}>
                                        <div className="flex items-center justify-between mb-2">
                                            <div className="flex items-center gap-2">
                                                <span className="text-sm font-bold text-gray-900">{flag.name}</span>
                                                <Badge variant="neutral" className="text-[10px]">{flag.key}</Badge>
                                            </div>
                                            <BeakerIcon className="h-5 w-5 text-gray-300 group-hover:text-primary-500 transition-colors" />
                                        </div>
                                        <p className="text-xs text-gray-500 line-clamp-2 h-8">{flag.description || 'No description provided.'}</p>
                                        <div className="mt-4 pt-4 border-t border-gray-50 flex items-center justify-between">
                                            <div className="flex items-center gap-1">
                                                <AdjustmentsHorizontalIcon className="h-3 w-3 text-gray-400" />
                                                <span className="text-[10px] text-gray-400 font-medium">Click to evaluate</span>
                                            </div>
                                            <Badge variant="neutral" className="text-[10px]">{flag.type}</Badge>
                                        </div>
                                    </Card>
                                ))
                            ) : (
                                filteredSegments.map((segment) => (
                                    <Card key={segment.id} className="p-4 hover:border-primary-300 transition-colors cursor-pointer group" onClick={() => setTestingTarget({ type: 'segment', id: segment.id, name: segment.name })}>
                                        <div className="flex items-center justify-between mb-2">
                                            <div className="flex items-center gap-2">
                                                <span className="text-sm font-bold text-gray-900">{segment.name}</span>
                                                <Badge variant="neutral" className="text-[10px]">{segment.key}</Badge>
                                            </div>
                                            <BeakerIcon className="h-5 w-5 text-gray-300 group-hover:text-primary-500 transition-colors" />
                                        </div>
                                        <p className="text-xs text-gray-500 line-clamp-2 h-8">{segment.description || 'No description provided.'}</p>
                                        <div className="mt-4 pt-4 border-t border-gray-50 flex items-center justify-between">
                                            <div className="flex items-center gap-1">
                                                <AdjustmentsHorizontalIcon className="h-3 w-3 text-gray-400" />
                                                <span className="text-[10px] text-gray-400 font-medium">Click to evaluate</span>
                                            </div>
                                            <Badge variant="neutral" className="text-[10px]">{(segment.rules || []).length} Rules</Badge>
                                        </div>
                                    </Card>
                                ))
                            )}

                            {(tab === 'flags' ? filteredFlags : filteredSegments).length === 0 && (
                                <div className="col-span-full py-12 text-center text-gray-400">
                                    <MagnifyingGlassIcon className="mx-auto h-12 w-12 opacity-20 mb-2" />
                                    <p>No {tab} found matching your filter.</p>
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
                        envId: selectedEnv || undefined
                    }}
                />
            )}
        </div>
    );
}
