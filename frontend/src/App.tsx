import { lazy, Suspense } from 'react';
import LandingPage from './pages/LandingPage';
import { usePath } from './app/router';

// The web app screens are only needed under /app, so keep them out of the landing bundle.
const AppRoot = lazy(() => import('./app/AppRoot'));

function App() {
  const path = usePath();
  if (path === '/app' || path.startsWith('/app/')) {
    return (
      <Suspense fallback={null}>
        <AppRoot />
      </Suspense>
    );
  }
  return <LandingPage />;
}

export default App;
