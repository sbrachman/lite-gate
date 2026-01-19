import { createContext, useContext, useState, useEffect, useCallback, ReactNode } from 'react';
import { projects as projectsApi, environments as environmentsApi } from '../services/api';
import type { Project, Environment } from '../types';

const STORAGE_KEY_PROJECT = 'litegate_selected_project';
const STORAGE_KEY_ENV = 'litegate_selected_environment';

interface ProjectContextValue {
  // Data
  projects: Project[];
  environments: Environment[];
  selectedProject: Project | null;
  selectedEnvironment: Environment | null;

  // Loading states
  loading: boolean;
  projectsLoading: boolean;
  environmentsLoading: boolean;

  // Actions
  selectProject: (projectId: string) => void;
  selectEnvironment: (environmentId: string) => void;
  refreshProjects: () => Promise<void>;
  refreshEnvironments: () => Promise<void>;
}

const ProjectContext = createContext<ProjectContextValue | null>(null);

export function ProjectProvider({ children }: { children: ReactNode }) {
  const [projects, setProjects] = useState<Project[]>([]);
  const [environments, setEnvironments] = useState<Environment[]>([]);
  const [selectedProjectId, setSelectedProjectId] = useState<string | null>(() => {
    return localStorage.getItem(STORAGE_KEY_PROJECT);
  });
  const [selectedEnvironmentId, setSelectedEnvironmentId] = useState<string | null>(() => {
    return localStorage.getItem(STORAGE_KEY_ENV);
  });
  const [projectsLoading, setProjectsLoading] = useState(true);
  const [environmentsLoading, setEnvironmentsLoading] = useState(false);

  // Computed values
  const selectedProject = projects.find(p => p.id === selectedProjectId) || null;
  const selectedEnvironment = environments.find(e => e.id === selectedEnvironmentId) || null;

  // Load projects on mount
  const loadProjects = useCallback(async () => {
    setProjectsLoading(true);
    try {
      const data = await projectsApi.list();
      setProjects(data || []);

      // If no project selected or selected project doesn't exist, select first one
      if (data && data.length > 0) {
        const savedProjectId = localStorage.getItem(STORAGE_KEY_PROJECT);
        const projectExists = data.some(p => p.id === savedProjectId);

        if (!savedProjectId || !projectExists) {
          setSelectedProjectId(data[0].id);
          localStorage.setItem(STORAGE_KEY_PROJECT, data[0].id);
        }
      }
    } catch (error) {
      console.error('Failed to load projects:', error);
    } finally {
      setProjectsLoading(false);
    }
  }, []);

  // Load environments when project changes
  const loadEnvironments = useCallback(async (projectId: string) => {
    setEnvironmentsLoading(true);
    try {
      const data = await environmentsApi.list(projectId);
      setEnvironments(data || []);

      // If no environment selected or selected environment doesn't exist, select first one
      if (data && data.length > 0) {
        const savedEnvId = localStorage.getItem(STORAGE_KEY_ENV);
        const envExists = data.some(e => e.id === savedEnvId);

        if (!savedEnvId || !envExists) {
          setSelectedEnvironmentId(data[0].id);
          localStorage.setItem(STORAGE_KEY_ENV, data[0].id);
        }
      } else {
        setSelectedEnvironmentId(null);
        localStorage.removeItem(STORAGE_KEY_ENV);
      }
    } catch (error) {
      console.error('Failed to load environments:', error);
      setEnvironments([]);
    } finally {
      setEnvironmentsLoading(false);
    }
  }, []);

  // Initial load
  useEffect(() => {
    loadProjects();
  }, [loadProjects]);

  // Load environments when project changes
  useEffect(() => {
    if (selectedProjectId) {
      loadEnvironments(selectedProjectId);
    } else {
      setEnvironments([]);
      setSelectedEnvironmentId(null);
    }
  }, [selectedProjectId, loadEnvironments]);

  // Actions
  const selectProject = useCallback((projectId: string) => {
    setSelectedProjectId(projectId);
    localStorage.setItem(STORAGE_KEY_PROJECT, projectId);
    // Clear environment selection - will be re-selected when environments load
    setSelectedEnvironmentId(null);
    localStorage.removeItem(STORAGE_KEY_ENV);
  }, []);

  const selectEnvironment = useCallback((environmentId: string) => {
    setSelectedEnvironmentId(environmentId);
    localStorage.setItem(STORAGE_KEY_ENV, environmentId);
  }, []);

  const refreshProjects = useCallback(async () => {
    await loadProjects();
  }, [loadProjects]);

  const refreshEnvironments = useCallback(async () => {
    if (selectedProjectId) {
      await loadEnvironments(selectedProjectId);
    }
  }, [selectedProjectId, loadEnvironments]);

  const value: ProjectContextValue = {
    projects,
    environments,
    selectedProject,
    selectedEnvironment,
    loading: projectsLoading || environmentsLoading,
    projectsLoading,
    environmentsLoading,
    selectProject,
    selectEnvironment,
    refreshProjects,
    refreshEnvironments,
  };

  return (
    <ProjectContext.Provider value={value}>
      {children}
    </ProjectContext.Provider>
  );
}

export function useProject() {
  const context = useContext(ProjectContext);
  if (!context) {
    throw new Error('useProject must be used within a ProjectProvider');
  }
  return context;
}
