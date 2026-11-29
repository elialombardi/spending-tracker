import { createElement, lazy } from 'react';
import type { AppRoute } from '../../shared/routing';

const BoxingEventsPage = lazy(() => import('./boxing/BoxingEventsPage'));
const YoutubeManager = lazy(() => import('./youtube/YoutubeManager').then(module => ({ default: module.YoutubeManager })));
const MarketplaceSearchPage = lazy(() => import('./marketplace/MarketplaceSearchPage'));

export const integrationsRoutes: AppRoute[] = [
  { path: '/boxing-events', element: createElement(BoxingEventsPage) },
  { path: '/youtube-manager', element: createElement(YoutubeManager) },
  { path: '/search', element: createElement(MarketplaceSearchPage) },
];
