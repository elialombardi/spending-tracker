// components/TimerEditModal.jsx
import { useState } from 'react';
import {
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Stack,
  TextField,
  Box,
  Typography,
} from '@mui/material';
import { secondsToTime, timeToSeconds, isValidTimeFormat } from '../times';
import { exerciseNames, validImageUrl } from '../exerciseGuides';
import ExerciseGuide from './ExerciseGuide';
import WgerLibrary from './WgerLibrary';
import { usePhotoCatalog } from './usePhotoCatalog';

const COLOR_OPTIONS = { Amber: '#f59e0b', Red: '#ef4444', Green: '#10b981', Blue: '#3b82f6', Purple: '#8b5cf6', Pink: '#ec4899' };

export default function TimerEditModal({ open, timer, onClose, onSave }) {
  const [name, setName] = useState(timer.name);
  const [lookupName, setLookupName] = useState(timer.lookupName ?? '');
  const { photos, failed } = usePhotoCatalog(open);
  const [duration, setDuration] = useState(() => secondsToTime(timer.duration));
  const [color, setColor] = useState(timer.color || '#3b82f6');
  const [error, setError] = useState('');
  const [description, setDescription] = useState(timer.description ?? '');
  const [imageUrl, setImageUrl] = useState(timer.imageUrl ?? '');
  const [browse, setBrowse] = useState(false);
  const invalidImage = imageUrl.trim() !== '' && !validImageUrl(imageUrl.trim());

  const handleSave = () => {
    // Validate the time format
    if (!isValidTimeFormat(duration)) {
      setError('Please use MM:SS format (e.g., 01:30)');
      return;
    }

    const durationInSeconds = timeToSeconds(duration);
    
    if (durationInSeconds <= 0) {
      setError('Duration must be greater than 0');
      return;
    }

    if (!name.trim()) {
      setError('Timer name is required');
      return;
    }

    onSave({
      ...timer,
      name: name.trim(),
      lookupName: lookupName.trim(),
      duration: durationInSeconds,
      color,
      description: description.trim(),
      imageUrl: imageUrl.trim(),
    });
    onClose();
  };

  const handleDurationChange = (e) => {
    const value = e.target.value;
    setDuration(value);
    
    // Clear error when user starts typing
    if (error) setError('');
    
    // Optional: Auto-format as user types (MM:SS)
    // This is a simple version - you can enhance it
    if (value.length === 2 && !value.includes(':')) {
      setDuration(value + ':');
    }
  };

  const handleClose = () => {
    setError('');
    onClose();
  };

  return (
    <Dialog open={open} onClose={handleClose} fullWidth maxWidth="xs">
      <DialogTitle sx={{ fontWeight: 'bold' }}>Edit Timer</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ mt: 1 }}>
          <TextField
            label="Timer Title"
            value={name}
            onChange={(e) => { setName(e.target.value); setLookupName(''); }}
            fullWidth
            size="small"
            error={!!error && !name.trim()}
            slotProps={{ htmlInput: { list: 'exercise-names' } }}
            helperText="Choose an illustrated exercise or type a custom title."
          />
          <datalist id="exercise-names">
            {exerciseNames.map(title => <option key={title} value={title} />)}
          </datalist>
          <TextField label="English lookup name" size="small" value={lookupName}
            onChange={event => setLookupName(event.target.value)}
            slotProps={{ htmlInput: { maxLength: 100, list: 'photo-names' } }}
            helperText={failed ? 'Photo suggestions unavailable.' : 'Optional. Choose a photo reference without changing the timer title.'} />
          <datalist id="photo-names">
            {photos?.map(entry => <option key={entry.name} value={entry.name} />)}
          </datalist>
          <Button variant="outlined" onClick={() => setBrowse(true)}>Browse wger library</Button>
          {browse && (
            <Dialog open fullWidth maxWidth="xs" onClose={() => setBrowse(false)}>
              <DialogTitle>wger exercise library</DialogTitle>
              <DialogContent sx={{ overflowWrap: 'anywhere' }}>
                <WgerLibrary title={lookupName.trim() || name} onSelect={title => {
                  setName(title);
                  setLookupName('');
                  setBrowse(false);
                }} />
              </DialogContent>
              <DialogActions><Button onClick={() => setBrowse(false)}>Cancel</Button></DialogActions>
            </Dialog>
          )}
          <TextField
            label="Duration (MM:SS)"
            value={duration}
            onChange={handleDurationChange}
            placeholder="01:30"
            fullWidth
            size="small"
            error={!!error}
            helperText={error || 'Format: MM:SS (e.g., 01:30 for 90 seconds)'}
             slotProps={{ htmlInput: { pattern: '[0-9]{2}:[0-9]{2}' } }}
          />
          <TextField label="Exercise notes" multiline minRows={2} maxRows={5} size="small"
            value={description} onChange={event => setDescription(event.target.value)}
            slotProps={{ htmlInput: { maxLength: 1000 } }} />
          <TextField label="Reference image URL" size="small" type="url"
            placeholder="https://..." error={invalidImage}
            helperText={invalidImage ? 'Use a valid HTTPS image URL.' : 'Optional. Use a direct link from a source you trust.'}
            value={imageUrl} onChange={event => setImageUrl(event.target.value)}
            slotProps={{ htmlInput: { maxLength: 2048 } }} />
          {name.trim() && <ExerciseGuide timer={{ ...timer, name, lookupName, description, imageUrl: imageUrl.trim() }} />}
          <Box>
            <Typography variant="caption" color="text.secondary" sx={{ mb: 1, display: 'block' }}>
              Color Badge
            </Typography>
            <Stack direction="row" spacing={1}>
              {Object.entries(COLOR_OPTIONS).map(([label, c]) => (
                <Box
                  component="button"
                  type="button"
                  aria-label={`${label} badge`}
                  aria-pressed={color === c}
                  key={c}
                  onClick={() => setColor(c)}
                  sx={{
                    width: 28,
                    height: 28,
                    borderRadius: '50%',
                    bgcolor: c,
                    cursor: 'pointer',
                    border: color === c ? '3px solid #000' : '2px solid transparent',
                    transition: 'all 0.2s',
                    '&:hover': {
                      transform: 'scale(1.1)',
                    },
                  }}
                />
              ))}
            </Stack>
          </Box>
        </Stack>
      </DialogContent>
      <DialogActions sx={{ p: 2 }}>
        <Button onClick={handleClose} color="inherit">
          Cancel
        </Button>
        <Button 
          onClick={handleSave} 
          variant="contained" 
          disabled={!name.trim() || !duration || !!error || invalidImage}
        >
          Save Changes
        </Button>
      </DialogActions>
    </Dialog>
  );
}