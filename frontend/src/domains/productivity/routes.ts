import { createElement, lazy } from 'react';
import type { AppRoute } from '../../shared/routing';

const MapPage = lazy(() => import('./locations/MapPage'));
const TagsPage = lazy(() => import('./locations/TagsPage'));
const CognitiveTraining = lazy(() => import('./cognitive/CognitiveTraining'));
const WorkoutPage = lazy(() => import('./workouts/WorkoutPage'));
const NotesPage = lazy(() => import('./notes/NotesPage'));
const DiaryPage = lazy(() => import('./diary/DiaryPage'));
const CalendarPage = lazy(() => import('./calendar/CalendarPage'));
const TasksPage = lazy(() => import('./tasks/TasksPage'));

export function productivityRoutes(canWrite: boolean): AppRoute[] {
  return [
    { path: '/map', element: createElement(MapPage) },
    { path: '/cognitive', element: createElement(CognitiveTraining) },
    { path: '/workout', element: createElement(WorkoutPage) },
    { path: '/notes', element: createElement(NotesPage, { canWrite }) },
    { path: '/diary', element: createElement(DiaryPage) },
    { path: '/calendar', element: createElement(CalendarPage) },
    { path: '/tasks', element: createElement(TasksPage), adminOnly: true },
    { path: '/admin/tags', element: createElement(TagsPage, { canWrite }), adminOnly: true },
  ];
}
