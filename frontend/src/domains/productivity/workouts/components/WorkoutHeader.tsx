// components/WorkoutHeader.jsx
import {
  Stack,
  Typography,
  FormControl,
  InputLabel,
  Select,
  MenuItem,
  Button,
} from '@mui/material';
import AddIcon from '@mui/icons-material/Add';
import ContentPasteIcon from '@mui/icons-material/ContentPaste';

export default function WorkoutHeader({
  selectedWorkoutId,
  workouts = [],
  onSelectWorkout,
  onOpenCreateModal,
  onImport,
  importDisabled,
}) {
  return (
    <Stack
      direction={{ xs: 'column', sm: 'row' }}
      spacing={2}
       sx={{ mb: 3 }}
    >
      <Typography variant="h5"  sx={{ fontWeight: "bold" }}>
        Workout Builder
      </Typography>

      <Stack direction="row" spacing={2} useFlexGap sx={{ flexWrap: 'wrap' }}>
        <FormControl size="small" sx={{ minWidth: 200 }}>
          <InputLabel id="workout-select-label">Load Saved Workout</InputLabel>
          <Select
            labelId="workout-select-label"
            value={selectedWorkoutId}
            label="Load Saved Workout"
            onChange={(e) => onSelectWorkout(e.target.value)}
          >
            <MenuItem value="">
              <em>+ New Blank Workout</em>
            </MenuItem>
            {workouts.map((w) => (
              <MenuItem key={w.id} value={w.id}>
                {w.name}
              </MenuItem>
            ))}
          </Select>
        </FormControl>

        <Button
          variant="outlined"
          startIcon={<AddIcon />}
          onClick={onOpenCreateModal}
        >
          New Session
        </Button>
        <Button variant="outlined" startIcon={<ContentPasteIcon />} onClick={onImport} disabled={importDisabled}>
          Import workout
        </Button>
      </Stack>
    </Stack>
  );
}