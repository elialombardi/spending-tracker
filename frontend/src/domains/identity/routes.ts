import { createElement, lazy } from 'react';
import type { AppRoute } from '../../shared/routing';

const RegisteredDevicesPage = lazy(() => import('./devices/RegisteredDevicesPage'));
const UsersPage = lazy(() => import('./users/UsersPage'));

export const identityRoutes: AppRoute[] = [
  { path: '/devices', element: createElement(RegisteredDevicesPage) },
  { path: '/users', element: createElement(UsersPage), adminOnly: true },
];
