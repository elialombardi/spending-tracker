import { createElement, lazy } from 'react';
import type { AppRoute } from '../../shared/routing';

const BoxingEventsPage = lazy(() => import('./boxing/BoxingEventsPage'));
const YoutubeManager = lazy(() => import('./youtube/YoutubeManager').then(module => ({ default: module.YoutubeManager })));
const MarketplaceSearchPage = lazy(() => import('./marketplace/MarketplaceSearchPage'));
const FantacalcioPage = lazy(() => import('./fantacalcio/FantacalcioPage'));
const TournamentPage = lazy(() => import('./fantacalcio/TournamentPage'));
const FantacalcioRules = lazy(() => import('./fantacalcio/RulesPage'));
const TelegramTestPage = lazy(() => import('./telegram/TelegramTestPage'));

export const integrationsRoutes: AppRoute[] = [
  { path: '/boxing-events', element: createElement(BoxingEventsPage) },
  { path: '/youtube-manager', element: createElement(YoutubeManager) },
  { path: '/search', element: createElement(MarketplaceSearchPage) },
  { path: '/fantacalcio', element: createElement(FantacalcioPage) },
  { path: '/fantacalcio/:id', element: createElement(TournamentPage) },
  { path: '/fantacalcio/rules', element: createElement(FantacalcioRules) },
  { path: '/telegram-test', element: createElement(TelegramTestPage), adminOnly: true },
];
