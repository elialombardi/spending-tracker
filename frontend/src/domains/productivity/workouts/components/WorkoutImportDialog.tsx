import { useState } from 'react';
import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, MenuItem, Stack, TextField, Typography,
} from '@mui/material';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import { workoutsApi } from '../api';
import { usePhotoCatalog } from './usePhotoCatalog';
import type { ImportedWorkout } from '../types';

const styles = [
  'Surprise me with a distinctive structure',
  'Build a ladder with changing work intervals',
  'Pair complementary movements in alternating blocks',
  'Progress from individual skills to a combination',
  'Use a flowing sequence with minimal position changes',
];

type Props = {
  onClose: () => void;
  onImported: (workout: ImportedWorkout) => void;
};

export default function WorkoutImportDialog({ onClose, onImported }: Props) {
  const [specifics, setSpecifics] = useState('');
  const [style, setStyle] = useState(styles[0]);
  const [catalog, setCatalog] = useState('off');
  const { photos, failed } = usePhotoCatalog(catalog !== 'off');
  const names = catalog === 'off' ? [] : photos?.filter(entry =>
    catalog === 'all' || entry.equipment === 'body only').map(entry => entry.name);
  const [text, setText] = useState('');
  const [copyStatus, setCopyStatus] = useState<'idle' | 'copied' | 'manual'>('idle');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const prompt = `Design one timed workout using these workout specifics:
${specifics.trim() || '[Enter goal, level, total time, equipment and constraints here]'}

Creative direction: ${style}. Respect the requested goal, level, time, equipment and limitations above all else.
Silently sketch three distinct ways to organize the workout, then choose the most engaging suitable one. Give each block a purpose. Vary movement patterns, pacing and transitions rather than repeating a generic circuit. Repeat deliberately for practice or progression. Balance sides and allow realistic recovery. Use established exercises, not invented variations.

Return only one valid JSON object, without Markdown or commentary. This illustrates field types, not a workout to copy:
{"name":"...","sessions":[{"name":"...","description":"...","rounds":1,"cycles":1,"roundPrepareDuration":0,"CycleRestDuration":0,"timers":[{"name":"...","lookupName":"...","description":"...","duration":30,"color":"#ef4444"}]}]}

Use nonempty names (workout up to 150 characters, sessions and timers up to 100). Include at least one session and one timer per session, in execution order. Use whole seconds. Timer durations, rounds and cycles must be positive integers. Timer color is optional (#RRGGBB).
Write all display names and descriptions in the requested language or the language of the specifics. For Italian workouts keep timer names in Italian. For each exercise set "lookupName" to its standard English exercise name (max 100 characters), including variation and equipment but no timing, numbering or coaching cues. Omit lookupName for rests. Never substitute a different variation for a photo. Put setup, movement and a technique cue in each exercise timer's "description" (plain text, max 1000 characters). A session may have its own optional "description" summary (max 1000 characters). Only "name" and "sessions" belong at the workout root. Do not include IDs, URLs or image links.
Prepare once per session. Verify the total by summing roundPrepareDuration + rounds * cycles * sum(timer durations) + (cycles - 1) * CycleRestDuration across sessions. Set unused preparation/rest to 0. Adjust intervals to meet the requested total exactly. Maximum 10,000 timer intervals after repetitions.${names?.length ? `
Prefer suitable exercises with photos. Copy the exact matching English lookupName from this list when available; go beyond it if needed:
${names.join(' | ')}` : ''}`;

  const copyPrompt = async () => {
    try {
      await navigator.clipboard.writeText(prompt);
      setCopyStatus('copied');
    } catch {
      setCopyStatus('manual');
    }
  };

  const submit = async () => {
    const input = text.trim();
    const json = input.match(/^```(?:json)?\s*([\s\S]*?)\s*```$/i)?.[1] ?? input;
    setError('');
    setSaving(true);
    try {
      JSON.parse(json);
      const workout = await workoutsApi.importWorkout(json);
      if (!workout?.id || !workout.sessions?.length) throw new Error('Missing workout in server response.');
      onImported(workout);
    } catch (err) {
      setError(err instanceof SyntaxError ? 'Paste one valid JSON object without extra text.'
        : err instanceof Error ? err.message : 'Failed to import workout.');
      setSaving(false);
    }
  };

  return (
    <Dialog open fullWidth maxWidth="sm" onClose={saving ? undefined : onClose}>
      <DialogTitle>Import workout</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ pt: 1 }}>
          <Typography>Describe your workout, then copy the prompt into your AI assistant.</Typography>
          <TextField label="Workout specifics" multiline minRows={2} maxRows={6}
            placeholder="20 minutes, beginner, no equipment, no jumping"
            value={specifics} onChange={(event) => {
              setSpecifics(event.target.value);
              setCopyStatus('idle');
            }} />
          <TextField select label="Creative direction" value={style}
            onChange={event => { setStyle(event.target.value); setCopyStatus('idle'); }}>
            {styles.map(option => <MenuItem key={option} value={option}>{option}</MenuItem>)}
          </TextField>
          <TextField select label="Photo names in AI prompt" value={catalog}
            onChange={event => { setCatalog(event.target.value); setCopyStatus('idle'); }}
            helperText={catalog === 'off' ? 'Add Free Exercise DB names for more photo matches. Guides work either way.'
              : failed ? 'Photo library unavailable. Select short prompt to continue.'
              : names ? `${names.length} exercise names will be added to the prompt.` : 'Loading photo library...'}>
            <MenuItem value="off">Short prompt</MenuItem>
            <MenuItem value="body">Bodyweight photo list</MenuItem>
            <MenuItem value="all">Full photo list (long prompt)</MenuItem>
          </TextField>
          <Button variant="outlined" startIcon={<ContentCopyIcon />} onClick={copyPrompt} disabled={!names}>
            {copyStatus === 'copied' ? 'Prompt copied' : 'Copy AI prompt'}
          </Button>
          {copyStatus === 'manual' && (
            <TextField label="Clipboard unavailable. Copy this prompt manually" multiline
              maxRows={6} value={prompt} slotProps={{ input: { readOnly: true } }} />
          )}
          <TextField label="Paste workout JSON" multiline minRows={5} maxRows={12}
            value={text} disabled={saving} onChange={(event) => {
              setText(event.target.value);
              setError('');
            }} />
          {error && <Alert severity="error" sx={{ overflowWrap: 'anywhere' }}>{error}</Alert>}
          <Typography variant="body2" color="text.secondary">
            This saves a new workout and its sessions. It replaces any unsaved changes in the builder.
          </Typography>
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} disabled={saving}>Cancel</Button>
        <Button variant="contained" onClick={submit} disabled={saving || !text.trim()}>
          {saving ? 'Creating...' : 'Create workout'}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
