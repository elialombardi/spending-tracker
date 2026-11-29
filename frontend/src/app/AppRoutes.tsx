import { Navigate, Route, Routes } from 'react-router-dom';
import { financeRoutes } from '../domains/finance/routes';
import { identityRoutes } from '../domains/identity/routes';
import { integrationsRoutes } from '../domains/integrations/routes';
import { productivityRoutes } from '../domains/productivity/routes';

type AppRoutesProps = {
  canWrite: boolean;
  isAdmin: boolean;
};

export function AppRoutes({ canWrite, isAdmin }: AppRoutesProps) {
  const routes = [...identityRoutes, ...financeRoutes, ...productivityRoutes(canWrite), ...integrationsRoutes];
  return (
    <Routes>
      <Route path="/" element={<Navigate to={isAdmin ? '/tasks' : '/map'} replace />} />
      {routes.filter(({ adminOnly }) => !adminOnly || isAdmin).map(({ path, element }) => (
        <Route key={path} path={path} element={element} />
      ))}
    </Routes>
  );
}
