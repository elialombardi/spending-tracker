import { createElement, lazy } from 'react';
import type { AppRoute } from '../../shared/routing';

const DashboardPage = lazy(() => import('./reports/DashboardPage'));
const FuelManager = lazy(() => import('./fuel/page'));

export const financeRoutes: AppRoute[] = [
  { path: '/dashboard', element: createElement(DashboardPage), adminOnly: true },
  { path: '/fuel-manager', element: createElement(FuelManager), adminOnly: true },
];
