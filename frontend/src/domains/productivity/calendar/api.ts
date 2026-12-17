import { baseApi } from '../../../shared/api/baseApi';

interface EventDetails {
  title: string;
  description: string;
  starts_at: string;
  ends_at: string;
  minutes: number | null;
  shared_with?: string[];
  version?: number;
}

export interface CalendarEvent extends EventDetails {
  id: number;
  owner: string;
  is_owner: boolean;
  shared_with: string[];
  version: number;
}

const events = '/calendar/events';
const link = '/calendar-telegram/link';

export interface CalendarTelegram {
  linked: boolean;
  can_link: boolean;
  enabled: boolean;
  briefing_time: string;
  briefing_zone: string;
}

export const calendarApi = baseApi.injectEndpoints({
  endpoints: build => ({
    calendarEvents: build.query<CalendarEvent[], { from: string; to: string }>({
      query: params => ({ url: events, params }),
      providesTags: ['Calendar'],
    }),
    saveCalendarEvent: build.mutation<void, EventDetails & { id?: number }>({
      query: ({ id, ...body }) => ({
        url: id ? `${events}/${id}` : events, method: id ? 'PUT' : 'POST', body,
      }),
      invalidatesTags: ['Calendar'],
    }),
    removeCalendarEvent: build.mutation<void, number>({
      query: id => ({ url: `${events}/${id}`, method: 'DELETE' }),
      invalidatesTags: ['Calendar'],
    }),
    calendarTelegram: build.query<CalendarTelegram, void>({
      query: () => link,
      providesTags: ['Calendar'],
    }),
    saveBriefing: build.mutation<void, { time: string; zone: string }>({
      query: body => ({ url: '/calendar-telegram/briefing', method: 'PUT', body }),
      invalidatesTags: ['Calendar'],
    }),
    recordBriefingWorkout: build.mutation<void, void>({
      query: () => ({ url: '/calendar-telegram/workout-completed', method: 'POST' }),
    }),
    requestCalendarLink: build.mutation<{ code: string }, void>({
      query: () => ({ url: link, method: 'POST' }),
    }),
    unlinkCalendar: build.mutation<void, void>({
      query: () => ({ url: link, method: 'DELETE' }),
      invalidatesTags: ['Calendar'],
    }),
  }),
});

export function errorMessage(error: unknown) {
  if (error && typeof error === 'object' && 'data' in error) {
    const data = error.data;
    if (data && typeof data === 'object' && 'message' in data && typeof data.message === 'string') {
      return data.message;
    }
  }
  return 'Calendar request failed. Please try again.';
}
