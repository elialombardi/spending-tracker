import { Suspense, useEffect, useState } from 'react';
import NavBar from './navigation/NavBar';
import LoginScreen from '../domains/identity/session/LoginScreen';
import Container from '@mui/material/Container';
import Box from '@mui/material/Box';
import { SIDEBAR_WIDTH } from './navigation/SidebarNav';
import { bootstrapDevelopmentSession, canWrite, isSessionExpired, login, logout, useAuthSession, isAdmin } from '../domains/identity/session/auth';
import { isDevelopmentEnv } from '../shared/config';
import { AppRoutes } from './AppRoutes';

const appVersion = import.meta.env.VITE_APP_VERSION;

function App({ themeName, setThemeName }) {
  const [sidebarCollapsed, setSidebarCollapsed] = useState(
    () => localStorage.getItem('spending-tracker.sidebar-collapsed') === 'true',
  );
  const { message, session, status } = useAuthSession();
  const canModify = canWrite(session);
  const isAdminUser = isAdmin(session);

  function toggleSidebar() {
    const collapsed = !sidebarCollapsed;
    localStorage.setItem('spending-tracker.sidebar-collapsed', String(collapsed));
    setSidebarCollapsed(collapsed);
  }

  useEffect(() => {
    if (session && isSessionExpired(session)) {
      logout('Your session expired. Please sign in again.', false);
      return;
    }
    if (!session && isDevelopmentEnv) {
      bootstrapDevelopmentSession().catch(error => {
        console.warn('Development auth bootstrap failed', error);
      });
    }
  }, [session]);

  if (!session) {
    return <LoginScreen errorMessage={message} isBusy={status === 'authenticating'} isDevelopment={isDevelopmentEnv} onSubmit={login} />;
  }

  return (
    <Box sx={{ ml: { md: sidebarCollapsed ? 0 : `${SIDEBAR_WIDTH}px` }, minWidth: 0 }}>
      <Container maxWidth="lg" sx={{ py: { xs: 1, sm: 2 }, px: { xs: 1, sm: 3 } }}>
        <a className="skip-link" href="#main-content">Skip to main content</a>
        <NavBar onLogout={() => logout()} session={session} themeName={themeName} setThemeName={setThemeName} sidebarCollapsed={sidebarCollapsed} onToggleSidebar={toggleSidebar} />
        <main id="main-content" tabIndex={-1}>
          <Suspense fallback={<Box sx={{ p: 3 }}>Loading…</Box>}>
            <AppRoutes canWrite={canModify} isAdmin={isAdminUser} />
          </Suspense>
        </main>
      </Container>
      <Box sx={{ mt: 2, textAlign: 'right', color: 'text.secondary', fontSize: '0.75rem', px: 2, py: 1 }}>
        Version {appVersion}
      </Box>
    </Box>
  );
}

export default App;
