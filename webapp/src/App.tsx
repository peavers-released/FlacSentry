import { useState } from 'react';
import { Navigation } from './components/Navigation';
import { Dashboard } from './components/Dashboard';
import { FileBrowser } from './components/FileBrowser';

function App() {
  const [currentView, setCurrentView] = useState('dashboard');

  const renderCurrentView = () => {
    switch (currentView) {
      case 'dashboard':
        return <Dashboard />;
      case 'files':
        return <FileBrowser />;
      default:
        return <Dashboard />;
    }
  };

  return (
    <div className="min-h-screen bg-base-300">
      <Navigation currentView={currentView} onViewChange={setCurrentView} />
      <main className="pt-4">
        {renderCurrentView()}
      </main>
    </div>
  );
}

export default App;