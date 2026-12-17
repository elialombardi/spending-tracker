import { useEffect, useState } from 'react';
import { Alert, Box, Button, IconButton, LinearProgress, Paper, Stack, TextField, Typography } from '@mui/material';
import { ChevronLeft, ChevronRight } from '@mui/icons-material';
import {
  addDays, addMonths, differenceInCalendarDays, eachDayOfInterval, endOfMonth, format,
  isSameDay, isSameMonth, startOfDay, startOfMonth, startOfWeek,
} from 'date-fns';
import { calendarApi, errorMessage, type CalendarEvent, type CalendarTelegram } from './api';
import EventDialog from './EventDialog';

const phrases = [
  'Start with one thing you can finish.',
  'Make room for the work that matters to you.',
  'A little practice today makes tomorrow easier.',
  'Give your next small step your full attention.',
  'Leave space for something that brings you joy.',
  'Ten quiet minutes can move a big idea forward.',
  'Count the progress you usually overlook.',
  'Choose a pace you can come back to tomorrow.',
  'Start before you have the perfect plan.',
  'Make a promise to yourself you can keep today.',
  'A moment of rest can give you a fresh start.',
  'Ask for help with one thing you have been carrying alone.',
  'Put your best energy into what you can change.',
  'Let curiosity guide your first step.',
  'Celebrate something you can do now that once felt hard.',
  'Give a good idea a place on your calendar.',
  'Today is another chance to try a different way.',
];

function DailyPhrase() {
  const [today, setToday] = useState(() => startOfDay(new Date()));
  useEffect(() => {
    const timer = window.setTimeout(() => setToday(startOfDay(new Date())), addDays(today, 1).getTime() - Date.now());
    return () => window.clearTimeout(timer);
  }, [today]);
  const index = differenceInCalendarDays(today, new Date(1970, 0, 1)) % phrases.length;
  return (
    <Paper sx={{ p: 2.5, bgcolor: 'primary.main', color: 'primary.contrastText' }}>
      <Typography variant="overline">{format(today, 'EEEE, MMMM d')}</Typography>
      <Typography variant="h5">{phrases[index]}</Typography>
    </Paper>
  );
}

function MorningBriefing({ settings }: { settings: CalendarTelegram }) {
  const [time, setTime] = useState(settings.briefing_time || '08:00');
  const [save, result] = calendarApi.useSaveBriefingMutation();
  const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const active = Boolean(settings.briefing_time);
  const unchanged = time === settings.briefing_time && zone === settings.briefing_zone;

  return (
    <Paper variant="outlined" sx={{ p: 2 }}>
      <Stack spacing={2} component="form" onSubmit={event => {
        event.preventDefault();
        if (!unchanged && settings.enabled && !result.isLoading) void save({ time, zone });
      }}>
        <Box>
          <Typography variant="h6" component="h2">Telegram morning briefing</Typography>
          <Typography role="status">
            {active ? `Scheduled daily at ${settings.briefing_time} (${settings.briefing_zone})` : 'Off'}
          </Typography>
          <Typography variant="body2" color="text.secondary">
            Receive your agenda, shared Notes to-do and shopping counts, last completed workout and a daily phrase.
            Admins also receive the remaining cycle budget. Only your linked private chat receives this message.
          </Typography>
        </Box>
        <Stack direction="row" useFlexGap spacing={1} sx={{ flexWrap: 'wrap', alignItems: 'center' }}>
          <TextField type="time" label="Delivery time" required size="small" value={time}
            disabled={!settings.enabled || result.isLoading} onChange={event => setTime(event.target.value)}
            slotProps={{ inputLabel: { shrink: true } }} />
          <Typography variant="body2">{zone}</Typography>
          <Button variant="contained" type="submit" disabled={!settings.enabled || result.isLoading || unchanged || !time}>
            {active ? 'Update schedule' : 'Enable briefing'}
          </Button>
          {active && <Button disabled={result.isLoading} onClick={() => void save({ time: '', zone: '' })}>
            Turn off briefing
          </Button>}
        </Stack>
        {result.error && <Alert severity="error">{errorMessage(result.error)}</Alert>}
      </Stack>
    </Paper>
  );
}

function TelegramSettings({ settings }: { settings: CalendarTelegram }) {
  const { linked, can_link: canLink } = settings;
  const [request, code] = calendarApi.useRequestCalendarLinkMutation();
  const [unlink, removal] = calendarApi.useUnlinkCalendarMutation();
  calendarApi.useCalendarTelegramQuery(undefined, { pollingInterval: code.data && !linked ? 5000 : 0 });
  useEffect(() => {
    if (linked && code.data) code.reset();
  }, [linked, code]);

  return (
    <Stack spacing={1} sx={{ alignItems: 'start' }}>
      {linked && <MorningBriefing key={`${settings.briefing_time}:${settings.briefing_zone}`} settings={settings} />}
      {linked ? <Button color="inherit" disabled={removal.isLoading} onClick={() => {
        if (window.confirm('Unlink Telegram and clear your morning briefing and all calendar reminders?')) void unlink();
      }}>Unlink Telegram</Button> : canLink ?
        <Button disabled={code.isLoading} onClick={() => void request()}>
          {code.data ? 'Get a new Telegram code' : 'Link Telegram for reminders'}
        </Button> : <Typography color="text.secondary">Telegram linking is disabled on this server.</Typography>}
      {!linked && code.data && (
        <Alert severity="info" onClose={code.reset}>
          Send this command in a private chat with the app’s Telegram bot within 10 minutes. Do not share it.
          <Box component="code" sx={{ display: 'block', userSelect: 'all', overflowWrap: 'anywhere' }}>/calendar {code.data.code}</Box>
        </Alert>
      )}
      {(code.error || removal.error) && <Alert severity="error">{errorMessage(code.error || removal.error)}</Alert>}
    </Stack>
  );
}

export default function CalendarPage() {
  const [day, setDay] = useState(() => startOfDay(new Date()));
  const [editing, setEditing] = useState<CalendarEvent | 'new' | null>(null);
  const first = startOfWeek(startOfMonth(day), { weekStartsOn: 1 });
  const lastWeek = startOfWeek(endOfMonth(day), { weekStartsOn: 1 });
  const days = eachDayOfInterval({ start: first, end: addDays(lastWeek, 6) });
  const query = calendarApi.useCalendarEventsQuery({
    from: first.toISOString(), to: addDays(lastWeek, 7).toISOString(),
  }, { pollingInterval: 60000, refetchOnMountOrArgChange: true });
  const telegram = calendarApi.useCalendarTelegramQuery(undefined, { refetchOnMountOrArgChange: true });
  const eventsOn = (date: Date) => (query.currentData ?? []).filter(event =>
    new Date(event.starts_at) < addDays(date, 1) && new Date(event.ends_at) > date);
  const agenda = eventsOn(day);

  return (
    <Stack spacing={2} sx={{ maxWidth: 1120, mx: 'auto' }}>
      <DailyPhrase />
      <Stack direction="row" sx={{ justifyContent: 'space-between', alignItems: 'center' }}>
        <Typography component="h1" variant="h4">Calendar</Typography>
        <Button variant="contained" onClick={() => setEditing('new')}>New event</Button>
      </Stack>
      {query.isError && <Alert severity="error" action={<Button onClick={query.refetch}>Retry</Button>}>
        {errorMessage(query.error)}
      </Alert>}
      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: '3fr 2fr' } }}>
        <Paper sx={{ p: { xs: 1, sm: 2 } }}>
          <Stack direction="row" sx={{ mb: 2, alignItems: 'center' }}>
            <IconButton aria-label="Previous month" onClick={() => setDay(addMonths(day, -1))}><ChevronLeft /></IconButton>
            <Typography variant="h6" component="h2">{format(day, 'MMMM yyyy')}</Typography>
            <IconButton aria-label="Next month" onClick={() => setDay(addMonths(day, 1))}><ChevronRight /></IconButton>
            <Button sx={{ ml: 'auto' }} onClick={() => setDay(startOfDay(new Date()))}>Today</Button>
          </Stack>
          <Box sx={{ display: 'grid', gridTemplateColumns: 'repeat(7, minmax(0, 1fr))', gap: 0.5 }}>
            {days.slice(0, 7).map(date => <Typography key={date.getDay()} align="center" variant="caption">
              {format(date, 'EEE')}
            </Typography>)}
            {days.map(date => {
              const count = eventsOn(date).length;
              return (
                <Button key={date.toISOString()} aria-label={`${format(date, 'PPP')}, ${count} events`}
                  aria-pressed={isSameDay(date, day)} onClick={() => setDay(date)}
                  variant={isSameDay(date, day) ? 'contained' : isSameDay(date, new Date()) ? 'outlined' : 'text'}
                  sx={{ minWidth: 0, height: { xs: 44, sm: 60 }, opacity: isSameMonth(date, day) ? 1 : 0.55 }}>
                  {date.getDate()}
                  {count > 0 && <Box sx={{ position: 'absolute', bottom: 5, width: 5, height: 5, borderRadius: '50%', bgcolor: 'currentColor' }} />}
                </Button>
              );
            })}
          </Box>
        </Paper>
        <Paper sx={{ p: 2, minWidth: 0 }}>
          <Typography component="h2" variant="h6">{format(day, 'EEEE, MMMM d')}</Typography>
          <Typography variant="caption" color="text.secondary">{Intl.DateTimeFormat().resolvedOptions().timeZone}</Typography>
          {query.isFetching && <LinearProgress />}
          {!agenda.length && query.currentData && <Typography sx={{ my: 3 }}>No events planned.</Typography>}
          {agenda.map(event => {
            const start = new Date(event.starts_at);
            const end = new Date(event.ends_at);
            const pattern = isSameDay(start, end) ? 'HH:mm' : 'MMM d, HH:mm';
            return (
              <Button key={event.id} fullWidth variant="outlined" onClick={() => setEditing(event)}
                sx={{ mt: 1.5, display: 'block', textAlign: 'left', textTransform: 'none', overflowWrap: 'anywhere' }}>
                <Typography variant="caption">{format(start, pattern)} – {format(end, pattern)}</Typography>
                <Typography sx={{ fontWeight: 600 }}>{event.title}</Typography>
                {event.description && <Typography variant="body2" color="text.secondary" noWrap>{event.description}</Typography>}
                <Typography variant="caption">
                  {event.is_owner ? (event.shared_with.length ? `Shared with ${event.shared_with.join(', ')}` : 'Private') : `By ${event.owner}`}
                  {event.minutes !== null && ` · Telegram: ${event.minutes ? `${event.minutes} min before` : 'at start'}`}
                </Typography>
              </Button>
            );
          })}
        </Paper>
      </Box>
      {telegram.isError && <Alert severity="error" action={<Button onClick={telegram.refetch}>Retry</Button>}>Could not check Telegram.</Alert>}
      {telegram.data && <>
        {!telegram.data.enabled && <Alert severity="warning">Telegram delivery is disabled on this server.</Alert>}
        <TelegramSettings settings={telegram.data} />
      </>}
      {editing && <EventDialog day={day} event={editing === 'new' ? undefined : editing}
        linked={telegram.data?.linked && telegram.data.enabled}
        close={date => { if (date) setDay(startOfDay(date)); setEditing(null); }} />}
    </Stack>
  );
}
