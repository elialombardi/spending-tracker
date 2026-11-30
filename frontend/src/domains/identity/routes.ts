import { createElement, lazy } from 'react';
import type { AppRoute } from '../../shared/routing';

const RegisteredDevicesPage = lazy(() => import('./devices/RegisteredDevicesPage'));
const PasskeysPage = lazy(() => import('./passkeys/PasskeysPage'));
const AuthenticatorPage = lazy(() => import('./mfa/AuthenticatorPage'));
const UsersPage = lazy(() => import('./users/UsersPage'));

export const identityRoutes: AppRoute[] = [
  { path: '/devices', element: createElement(RegisteredDevicesPage) },
  { path: '/passkeys', element: createElement(PasskeysPage) },
  { path: '/authenticator', element: createElement(AuthenticatorPage) },
  { path: '/users', element: createElement(UsersPage), adminOnly: true },
];
