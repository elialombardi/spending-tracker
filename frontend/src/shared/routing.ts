import type { ReactElement } from 'react';

export type AppRoute = {
  path: string;
  element: ReactElement;
  adminOnly?: boolean;
};
