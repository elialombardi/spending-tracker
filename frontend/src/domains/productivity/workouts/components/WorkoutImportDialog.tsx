import { useState } from 'react';
import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, Stack, TextField, Typography,
} from '@mui/material';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import { workoutsApi } from '../api';
import { exerciseNames } from '../exerciseGuides';
import type { ImportedWorkout } from '../types';

type Props = {
  onClose: () => void;
  onImported: (workout: ImportedWorkout) => void;
};

export default function WorkoutImportDialog({ onClose, onImported }: Props) {
  const [specifics, setSpecifics] = useState('');
  const [text, setText] = useState('');
  const [copyStatus, setCopyStatus] = useState<'idle' | 'copied' | 'manual'>('idle');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  const prompt = `Design one timed workout using these workout specifics:
${specifics.trim() || '[Enter goal, level, total time, equipment and constraints here]'}

Return only valid JSON, without Markdown or commentary. Follow this example structure exactly:
{"name":"Intervals","sessions":[{"name":"Circuit","rounds":3,"cycles":2,"roundPrepareDuration":10,"CycleRestDuration":60,"timers":[{"name":"March in place","duration":30,"color":"#ef4444"},{"name":"Rest","duration":15,"color":"#10b981"}]}]}

Use nonempty names (workout up to 150 characters, sessions and timers up to 100). Include at least one session and one timer per session, in execution order. Use whole seconds. Timer durations, rounds and cycles must be positive integers. Timer color is optional (#RRGGBB).
Prefer these exact illustrated timer names when appropriate: ${exerciseNames.join(', ')}. Never substitute a similar name for a different variation. For other exercises use a precise English or Italian exercise name for wger lookup, including the variation but no numbering or timing. Put setup and movement instructions in each exercise timer's "description" field (plain text in the user's language, max 1000 characters). A session may have its own optional "description" summary (max 1000 characters). Only "name" and "sessions" belong at the workout root. Do not include wger IDs, URLs or image links.
Prepare once per session (roundPrepareDuration), repeat its timer list for each round, then repeat that block for each cycle. Rest only between cycles (CycleRestDuration). Set unused preparation/rest to 0. Include all intervals and rests in the requested total time. Maximum 10,000 timer intervals after repetitions.`;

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
          <Button variant="outlined" startIcon={<ContentCopyIcon />} onClick={copyPrompt}>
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
