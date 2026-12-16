import { Box, Button, Typography } from '@mui/material';
import ArrowBackIcon from '@mui/icons-material/ArrowBack';
import ExerciseGuide from '../ExerciseGuide';

export function WorkoutHeader({ workoutName, onFinish, timer, onPause }) {
  return (
    <Box
      sx={{
        display: 'grid',
        gridTemplateColumns: '80px 1fr 80px',
        alignItems: 'center',
        width: '100%',
        flexShrink: 0,
      }}
    >
      <Button
        startIcon={<ArrowBackIcon />}
        sx={{
          color: '#fff',
          textTransform: 'none',
          fontSize: '1rem',
          fontWeight: 700,
          justifySelf: 'start',
          p: 0,
          minWidth: 'auto',
        }}
        onClick={onFinish}
      >
        Exit
      </Button>

      <Typography
        variant="h6"

        noWrap
        sx={{ fontWeight: "800", ...({
          textAlign: 'center',
          fontSize: '1.15rem',
          letterSpacing: 0.5,
        }) }}
      >
        {workoutName || 'Workout'}
      </Typography>

      {timer && <ExerciseGuide timer={timer} onPause={onPause} />}
    </Box>
  );
}