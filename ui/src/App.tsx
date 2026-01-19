import { Routes, Route, Navigate } from 'react-router-dom';
import { useAuth } from './hooks/useAuth';
import { ProjectProvider } from './contexts/ProjectContext';
import Layout from './components/Layout';
import Login from './pages/Login';
import Dashboard from './pages/Dashboard';
import Flags from './pages/Flags';
import FlagDetail from './pages/FlagDetail';
import Segments from './pages/Segments';
import Webhooks from './pages/Webhooks';
import Settings from './pages/Settings';
import Playground from './pages/Playground';
import Insights from './pages/Insights';

function App() {
  const { user, loading, logout, checkAuth } = useAuth();

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary-600" />
      </div>
    );
  }

  if (!user) {
    return <Login onSuccess={checkAuth} />;
  }

  return (
    <ProjectProvider>
      <Layout user={user} onLogout={logout}>
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/flags" element={<Flags />} />
          <Route path="/flags/:id" element={<FlagDetail />} />
          <Route path="/segments" element={<Segments />} />
          <Route path="/webhooks" element={<Webhooks />} />
          <Route path="/playground" element={<Playground />} />
          <Route path="/insights" element={<Insights />} />
          <Route path="/settings" element={<Settings />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </Layout>
    </ProjectProvider>
  );
}

export default App;
