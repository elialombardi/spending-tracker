export interface Timer {
  id?: number;
  sessionId?: number;
  name: string;
  duration: number;
  color?: string;
  description?: string;
  imageUrl?: string;
  lookupName?: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  meta: {
    totalItems: number;
    totalPages: number;
    page: number;
    limit: number;
  };
}

export interface Session {
  id?: number;
  name: string;
  description?: string;
  rounds?: number;
  cycles?: number;
  CycleRestDuration?: number;
  roundPrepareDuration?: number;
  timers: Timer[];
}

export interface Workout {
  id?: number;
  name: string;
  sessions?: Session[];
  sessionIds?: number[];
}

export type ImportedWorkout = Required<Pick<Workout, 'id' | 'name' | 'sessions'>>;
