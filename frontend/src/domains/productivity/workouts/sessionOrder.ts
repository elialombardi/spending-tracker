import type { Session } from './types';

export type SessionSort = 'nameAsc' | 'nameDesc' | 'shortest' | 'longest';

export function calculateSessionDuration(session: Session) {
  const round = session.timers.reduce((sum, timer) => sum + timer.duration, 0);
  const cycles = session.cycles ?? 1;
  return (session.roundPrepareDuration ?? 0) + round * (session.rounds ?? 1) * cycles
    + (session.CycleRestDuration ?? 0) * (cycles - 1);
}

export function sortSessions<T extends Session>(sessions: T[], sort: SessionSort): T[] {
  if (sort === 'nameAsc' || sort === 'nameDesc') {
    const collator = new Intl.Collator(undefined, { numeric: true, sensitivity: 'base' });
    const direction = sort === 'nameAsc' ? 1 : -1;
    return [...sessions].sort((a, b) => direction * collator.compare(a.name, b.name));
  }
  const direction = sort === 'shortest' ? 1 : -1;
  return sessions.map(session => ({ session, duration: calculateSessionDuration(session) }))
    .sort((a, b) => direction * (a.duration - b.duration))
    .map(item => item.session);
}

export function moveSession<T>(sessions: T[], from: number, to: number) {
  const reordered = [...sessions];
  const [session] = reordered.splice(from, 1);
  reordered.splice(to, 0, session);
  return reordered;
}
