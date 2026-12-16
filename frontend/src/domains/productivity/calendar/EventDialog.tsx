import { useState } from 'react';
import { Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, Stack, TextField, Typography } from '@mui/material';
import { addHours, format, setHours, startOfDay } from 'date-fns';
import { calendarApi, errorMessage, type CalendarEvent } from './api';

const localTime = (date: Date) => format(date, "yyyy-MM-dd'T'HH:mm");

interface Props {
  event?: CalendarEvent;
  day: Date;
  linked: boolean;
  close: (date?: Date) => void;
}

export default function EventDialog({ event, day, linked, close }: Props) {
  const owner = !event || event.is_owner;
  const initial = event ? new Date(event.starts_at) : setHours(startOfDay(day), 9);
  const [start, setStart] = useState(localTime(initial));
  const [end, setEnd] = useState(localTime(event ? new Date(event.ends_at) : addHours(initial, 1)));
  const [minutes, setMinutes] = useState(event?.minutes?.toString() ?? '');
  const [save, saving] = calendarApi.useSaveCalendarEventMutation();
  const [remove, removing] = calendarApi.useRemoveCalendarEventMutation();
  const busy = saving.isLoading || removing.isLoading;
  const invalid = !start || !end || new Date(end) <= new Date(start);

  return (
    <Dialog open fullWidth onClose={() => !busy && close()}>
      <DialogTitle>{event ? 'Edit event' : 'New event'}</DialogTitle>
      <form onSubmit={async e => {
        e.preventDefault();
        if (invalid || busy) return;
        const fields = new FormData(e.currentTarget);
        const result = await save({
          id: event?.id, version: event?.version,
          title: String(fields.get('title')).trim(), description: String(fields.get('description')),
          starts_at: new Date(start).toISOString(), ends_at: new Date(end).toISOString(),
          minutes: minutes === '' ? null : Number(minutes),
          shared_with: owner ? String(fields.get('users')).split(',').map(s => s.trim()).filter(Boolean) : undefined,
        });
        if (!result.error) close(new Date(start));
      }}>
        <DialogContent>
          <Stack spacing={2}>
            {(saving.error || removing.error) && <Alert severity="error">{errorMessage(saving.error || removing.error)}</Alert>}
            <TextField required autoFocus name="title" label="Title" defaultValue={event?.title} />
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
              <TextField fullWidth required type="datetime-local" label="Starts" value={start}
                onChange={e => setStart(e.target.value)} />
              <TextField fullWidth required type="datetime-local" label="Ends" value={end}
                onChange={e => setEnd(e.target.value)} error={invalid}
                helperText={invalid ? 'End must be after start.' : undefined} />
            </Stack>
            <TextField multiline minRows={2} name="description" label="Details" defaultValue={event?.description} />
            {owner ? <TextField name="users" label="Share with" defaultValue={event?.shared_with.join(', ')}
              helperText="Comma-separated usernames. Everyone listed can edit event details." />
              : <Typography>Shared by {event.owner}. Changes to the event are visible to everyone.</Typography>}
            <TextField type="number" label="My Telegram reminder (minutes before)" value={minutes}
              onChange={e => setMinutes(e.target.value)} disabled={!linked && minutes === ''}
              slotProps={{ htmlInput: { min: 0, max: 40320, step: 1 } }}
              helperText={linked ? 'Blank for off, 0 at start. Overdue reminders send immediately for upcoming events.' : 'Link Telegram on the calendar to enable reminders.'} />
          </Stack>
        </DialogContent>
        <DialogActions>
          {event && <Button color="error" disabled={busy} sx={{ mr: 'auto' }} onClick={async () => {
            if (!window.confirm(owner ? 'Delete this event for everyone?' : 'Leave this event?')) return;
            const result = await remove(event.id);
            if (!result.error) close();
          }}>{owner ? 'Delete' : 'Leave'}</Button>}
          <Button disabled={busy} onClick={() => close()}>Cancel</Button>
          <Button type="submit" variant="contained" disabled={invalid || busy}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
