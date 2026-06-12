import { Routes, Route, useNavigate, useLocation } from 'react-router-dom';
import { MantineProvider } from '@mantine/core';
import {
  IconLayoutDashboard,
  IconWallet,
  IconArrowsRightLeft,
  IconTags,
  IconChartBar,
  IconSettings,
  IconMenu,
  IconX,
  IconChevronRight,
  IconUser,
  IconWand,
  IconBook,
  IconChevronDown,
  IconCalendar,
  IconUpload,
} from '@tabler/icons-react';
import { useState, useCallback } from 'react';

import { BookProvider, useBook } from './lib/book';
import FileMenu from './components/FileMenu';
import Dashboard from './components/Dashboard/Dashboard';
import AccountList from './components/Accounts/AccountList';
import TransactionList from './components/Transactions/TransactionList';
import CategoryList from './components/Categories/CategoryList';
import PayeeList from './components/Payees/PayeeList';
import TagList from './components/Tags/TagList';
import AssignmentList from './components/Assignments/AssignmentList';
import Reports from './components/Reports/Reports';
import SettingsPanel from './components/Settings/SettingsPanel';
import ScheduledList from './components/Scheduled/ScheduledList';
import ImportWizard from './components/Import/ImportWizard';

const mainNavItems = [
  { icon: IconLayoutDashboard, label: 'Dashboard', href: '/dashboard' },
  { icon: IconWallet, label: 'Accounts', href: '/accounts' },
  { icon: IconArrowsRightLeft, label: 'Transactions', href: '/transactions' },
];

const dictionaryNavItems = [
  { icon: IconTags, label: 'Categories', href: '/categories' },
  { icon: IconUser, label: 'Payees', href: '/payees' },
  { icon: IconBook, label: 'Tags', href: '/tags' },
  { icon: IconWand, label: 'Assignments', href: '/assignments' },
];

const reportNavItems = [
  { icon: IconChartBar, label: 'Reports', href: '/reports' },
];

const toolsNavItems = [
  { icon: IconCalendar, label: 'Scheduled', href: '/scheduled' },
  { icon: IconUpload, label: 'Import', href: '/import' },
];

const settingsNavItems = [
  { icon: IconSettings, label: 'Settings', href: '/settings' },
];

function AppContent() {
  const [sidebarOpen, setSidebarOpen] = useState(true);
  const [dictionaryExpanded, setDictionaryExpanded] = useState(true);
  const [dashboardKey, setDashboardKey] = useState(0);
  const { isLoaded, bookSummary } = useBook();
  const navigate = useNavigate();
  const location = useLocation();

  const currentPath = location.pathname;

  const handleFileOpen = useCallback(() => {
    setDashboardKey(k => k + 1);
    navigate('/dashboard');
  }, [navigate]);

  const handleBtnMouseEnter = useCallback((e: React.MouseEvent<HTMLButtonElement>) => {
    const target = e.currentTarget;
    target.style.backgroundColor = '#22222e';
    target.style.color = 'white';
    target.style.transform = 'scale(1.05)';
  }, []);

  const handleBtnMouseLeave = useCallback((e: React.MouseEvent<HTMLButtonElement>) => {
    const target = e.currentTarget;
    target.style.backgroundColor = 'transparent';
    target.style.color = '#a1a1aa';
    target.style.transform = 'scale(1)';
    target.style.boxShadow = 'none';
  }, []);

  const handleBtnMouseDown = useCallback((e: React.MouseEvent<HTMLButtonElement>) => {
    const target = e.currentTarget;
    target.style.transform = 'scale(0.95)';
    target.style.boxShadow = 'inset 0 2px 6px rgba(0, 0, 0, 0.4)';
  }, []);

  const handleBtnMouseUp = useCallback((e: React.MouseEvent<HTMLButtonElement>) => {
    const target = e.currentTarget;
    target.style.transform = 'scale(1)';
    target.style.boxShadow = 'none';
  }, []);

  const renderNavGroup = (items: typeof mainNavItems) => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: '4px' }}>
      {items.map((item) => {
        const isActive = currentPath === item.href;
        return (
          <button
            key={item.href}
            onClick={() => navigate(item.href)}
            style={{
              display: 'flex',
              alignItems: 'center',
              gap: '12px',
              padding: '10px 16px',
              marginLeft: '8px',
              borderRadius: '10px',
              backgroundColor: isActive ? 'rgba(99, 102, 241, 0.15)' : 'transparent',
              border: isActive ? '1px solid rgba(99, 102, 241, 0.2)' : 'none',
              color: isActive ? '#818cf8' : '#a1a1aa',
              textDecoration: 'none',
              transition: 'all 0.15s cubic-bezier(0.4, 0, 0.2, 1)',
              cursor: 'pointer',
              userSelect: 'none',
              fontSize: '13px',
              fontWeight: '500',
            }}
            onMouseEnter={handleBtnMouseEnter}
            onMouseLeave={handleBtnMouseLeave}
            onMouseDown={handleBtnMouseDown}
            onMouseUp={handleBtnMouseUp}
          >
            <item.icon style={{ width: '18px', height: '18px', flexShrink: 0 }} />
            <span style={{ flex: 1, textAlign: 'left' }}>{item.label}</span>
            {isActive && (
              <IconChevronRight style={{ width: '14px', height: '14px', color: '#818cf8' }} />
            )}
          </button>
        );
      })}
    </div>
  );

  return (
    <div style={{ display: 'flex', height: '100vh', backgroundColor: '#0a0a0f', overflow: 'hidden' }}>
      {/* Sidebar */}
      <aside
        style={{
          position: 'fixed',
          left: '0',
          top: '0',
          height: '100%',
          width: sidebarOpen ? '240px' : '0px',
          backgroundColor: '#111118',
          borderRight: '1px solid #1f1f2e',
          zIndex: 50,
          transition: 'width 0.3s ease-in-out',
          overflow: 'hidden',
          paddingTop: '0px',
        }}
      >
        <div style={{ padding: '16px 20px' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
            <div 
              style={{
                width: '40px',
                height: '40px',
                borderRadius: '10px',
                background: 'linear-gradient(135deg, #6366f1 0%, #8b5cf6 100%)',
                boxShadow: '0 4px 16px rgba(99, 102, 241, 0.3)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <IconWallet style={{ width: '22px', height: '22px', color: 'white' }} />
            </div>
            <div>
              <h1 style={{ fontWeight: 'bold', fontSize: '16px', color: 'white', margin: '0' }}>GoHomeBank</h1>
              <p style={{ fontSize: '11px', color: '#71717a', margin: '2px 0 0' }}>Finance Manager</p>
            </div>
          </div>
        </div>
        
        <nav style={{ padding: '8px 0' }}>
          <div style={{ padding: '8px 0 4px' }}>
            <div style={{ padding: '8px 16px 4px', fontSize: '10px', fontWeight: '600', color: '#52525b', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
              Main
            </div>
            {renderNavGroup(mainNavItems)}
          </div>

          <div style={{ padding: '8px 0' }}>
            <button
              onClick={() => setDictionaryExpanded(!dictionaryExpanded)}
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: '8px',
                width: '100%',
                padding: '4px 16px',
                backgroundColor: 'transparent',
                border: 'none',
                color: '#52525b',
                fontSize: '10px',
                fontWeight: '600',
                textTransform: 'uppercase',
                letterSpacing: '0.5px',
                cursor: 'pointer',
                transition: 'color 0.15s',
              }}
              onMouseEnter={(e) => { (e.currentTarget as HTMLButtonElement).style.color = '#71717a'; }}
              onMouseLeave={(e) => { (e.currentTarget as HTMLButtonElement).style.color = '#52525b'; }}
            >
              <IconChevronDown 
                style={{ 
                  width: '14px', 
                  height: '14px', 
                  transition: 'transform 0.2s',
                  transform: dictionaryExpanded ? 'rotate(0deg)' : 'rotate(-90deg)',
                }} 
              />
              Dictionary
            </button>
            {dictionaryExpanded && renderNavGroup(dictionaryNavItems)}
          </div>

          <div style={{ padding: '8px 0' }}>
            <div style={{ padding: '8px 16px 4px', fontSize: '10px', fontWeight: '600', color: '#52525b', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
              Reports
            </div>
            {renderNavGroup(reportNavItems)}
          </div>

          <div style={{ padding: '8px 0' }}>
            <div style={{ padding: '8px 16px 4px', fontSize: '10px', fontWeight: '600', color: '#52525b', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
              Tools
            </div>
            {renderNavGroup(toolsNavItems)}
          </div>

          <div style={{ padding: '8px 0' }}>
            <div style={{ padding: '8px 16px 4px', fontSize: '10px', fontWeight: '600', color: '#52525b', textTransform: 'uppercase', letterSpacing: '0.5px' }}>
              Settings
            </div>
            {renderNavGroup(settingsNavItems)}
          </div>
        </nav>

        <div style={{ position: 'absolute', bottom: '0', left: '0', right: '0', padding: '0 16px 20px' }}>
          <div style={{ 
            padding: '14px', 
            borderRadius: '10px',
            backgroundColor: '#1a1a24',
            border: '1px solid #1f1f2e',
          }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '10px' }}>
              <div 
                style={{
                  width: '36px',
                  height: '36px',
                  borderRadius: '50%',
                  background: 'linear-gradient(135deg, #22c55e 0%, #10b981 100%)',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                }}
              >
                <span style={{ fontSize: '11px', fontWeight: 'bold', color: 'white' }}>GB</span>
              </div>
              <div style={{ flex: '1', minWidth: '0' }}>
                <p style={{ fontSize: '13px', fontWeight: '500', color: 'white', margin: '0', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {bookSummary?.title || 'GoHomeBank'}
                </p>
                <p style={{ fontSize: '11px', color: '#71717a', margin: '2px 0 0' }}>
                  {isLoaded ? `${bookSummary?.accounts || 0} Accounts` : 'No Book Loaded'}
                </p>
              </div>
              <div style={{ width: '8px', height: '8px', borderRadius: '50%', backgroundColor: isLoaded ? '#22c55e' : '#71717a' }}></div>
            </div>
          </div>
        </div>
      </aside>

      <div style={{ flex: '1', display: 'flex', flexDirection: 'column', marginLeft: sidebarOpen ? '240px' : '0px', transition: 'margin-left 0.3s ease-in-out' }}>
        <header style={{
          height: '52px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '0 20px',
          backgroundColor: '#111118',
          borderBottom: '1px solid #1f1f2e',
        }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '14px' }}>
            <button
              onClick={() => setSidebarOpen(!sidebarOpen)}
              style={{
                padding: '7px',
                borderRadius: '7px',
                backgroundColor: 'transparent',
                border: 'none',
                color: '#a1a1aa',
                cursor: 'pointer',
                transition: 'all 0.15s cubic-bezier(0.4, 0, 0.2, 1)',
                userSelect: 'none',
              }}
              onMouseEnter={handleBtnMouseEnter}
              onMouseLeave={handleBtnMouseLeave}
              onMouseDown={handleBtnMouseDown}
              onMouseUp={handleBtnMouseUp}
              data-wails-no-drag
            >
              {sidebarOpen ? <IconX style={{ width: '18px', height: '18px' }} /> : <IconMenu style={{ width: '18px', height: '18px' }} />}
            </button>
            <div>
              <h1 style={{ fontSize: '16px', fontWeight: '600', color: 'white', margin: '0' }}>
                {[...mainNavItems, ...dictionaryNavItems, ...reportNavItems, ...toolsNavItems, ...settingsNavItems]
                  .find((item) => currentPath === item.href)?.label || 'Dashboard'}
              </h1>
            </div>
          </div>
          
          <div data-wails-no-drag>
            <FileMenu onOpen={handleFileOpen} />
          </div>
        </header>

        <main style={{ flex: '1', overflow: 'auto', padding: '20px' }}>
          <div style={{ maxWidth: '1200px', margin: '0 auto' }}>
            <MantineProvider>
              <Routes>
                <Route path="/" element={<Dashboard key={dashboardKey} />} />
              <Route path="/dashboard" element={<Dashboard key={dashboardKey} />} />
                <Route path="/accounts" element={<AccountList />} />
                <Route path="/transactions" element={<TransactionList />} />
                <Route path="/categories" element={<CategoryList />} />
                <Route path="/payees" element={<PayeeList />} />
                <Route path="/tags" element={<TagList />} />
                <Route path="/assignments" element={<AssignmentList />} />
                <Route path="/reports" element={<Reports />} />
                <Route path="/scheduled" element={<ScheduledList />} />
                <Route path="/import" element={<ImportWizard />} />
                <Route path="/settings" element={<SettingsPanel />} />
              </Routes>
            </MantineProvider>
          </div>
        </main>
      </div>
    </div>
  );
}

function App() {
  return (
    <BookProvider>
      <AppContent />
    </BookProvider>
  );
}

export default App;