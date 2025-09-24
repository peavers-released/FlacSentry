interface NavigationProps {
  currentView: string;
  onViewChange: (view: string) => void;
}

export function Navigation({ currentView, onViewChange }: NavigationProps) {
  return (
    <div className="navbar bg-base-100">
      <div className="navbar-start">
        <div className="dropdown">
          <div tabIndex={0} role="button" className="btn btn-ghost lg:hidden">
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" d="M4 6h16M4 12h8m-8 6h16"></path>
            </svg>
          </div>
          <ul tabIndex={0} className="menu menu-sm dropdown-content bg-base-100 rounded-box z-1 mt-3 w-52 p-2">
            <li><button onClick={() => onViewChange('dashboard')}>Dashboard</button></li>
            <li><button onClick={() => onViewChange('files')}>Files</button></li>
          </ul>
        </div>
        <span className="btn btn-ghost text-xl">FlacSentry</span>
      </div>

      <div className="navbar-end">
          <ul className="menu menu-horizontal px-1">
              <li>
                  <button
                      className={currentView === 'dashboard' ? 'active' : ''}
                      onClick={() => onViewChange('dashboard')}
                  >
                      Dashboard
                  </button>
              </li>
              <li>
                  <button
                      className={currentView === 'files' ? 'active' : ''}
                      onClick={() => onViewChange('files')}
                  >
                      Files
                  </button>
              </li>
          </ul>
      </div>
    </div>
  );
}