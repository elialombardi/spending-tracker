import { useMemo } from 'react';
import {
  IconButton,
  List,
  ListItem,
  ListItemText,
  Paper,
  TextField,
  Typography,
  Box,
  Chip,
} from '@mui/material';
import Delete from '@mui/icons-material/Delete';
import FitnessCenter from '@mui/icons-material/FitnessCenter';
import AccessTimeIcon from '@mui/icons-material/AccessTime';
import WorkoutActions from './WorkoutActions';
import ReorderButtons from '../../../../shared/ui/ReorderButtons';
import ExerciseGuide from './ExerciseGuide';
import { needsGuide } from '../exerciseGuides';
import { calculateSessionDuration, moveSession, sortSessions } from '../sessionOrder';
import SessionSortMenu from './SessionSortMenu';
import { useSessionDrag } from './useSessionDrag';

// Utility function to format duration
function formatDuration(seconds) {
  if (!seconds || seconds < 0) return '0s';
  
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remainingSeconds = seconds % 60;
  
  const parts = [];
  if (hours > 0) parts.push(`${hours}h`);
  if (minutes > 0) parts.push(`${minutes}m`);
  if (remainingSeconds > 0 || parts.length === 0) parts.push(`${remainingSeconds}s`);
  
  return parts.join(' ');
}

export default function WorkoutAssembly({
  workoutName,
  onWorkoutNameChange,
  workoutSequence,
  onRemoveFromWorkout,
  onStartWorkout,
  selectedWorkoutId,
  savingWorkout,
  onSaveWorkout,
  onDeleteWorkout,
  onReorderSessions,
}) {
  const move = (from: number, to: number) => onReorderSessions(moveSession(workoutSequence, from, to));
  const { dragProps, source, target } = useSessionDrag(move, savingWorkout);

  // Calculate total workout duration
  const totalWorkoutDuration = useMemo(() => {
    return workoutSequence.reduce((total, session) => {
      return total + calculateSessionDuration(session);
    }, 0);
  }, [workoutSequence]);

  const formattedDuration = formatDuration(totalWorkoutDuration);

  return (
    <Paper sx={{ p: 3, bgcolor: 'action.hover' }} elevation={2}>
      {/* Header with alignment fix */}
      <Box 
        sx={{ 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'space-between',
          mb: 1 
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <FitnessCenter sx={{ fontSize: 24 }} />
          <Typography variant="h6"  sx={{ fontWeight: "bold" }}>
            Current Workout
          </Typography>
        </Box>
        
        {/* Total Duration Badge */}
        {workoutSequence.length > 0 && (
          <Chip
            icon={<AccessTimeIcon />}
            label={formattedDuration}
            color="primary"
            size="medium"
            sx={{ 
              fontWeight: 700,
              '& .MuiChip-icon': { 
                color: 'inherit' 
              }
            }}
          />
        )}
      </Box>

      <TextField
        label="Workout Title"
        value={workoutName}
        onChange={(e) => onWorkoutNameChange(e.target.value)}
        size="small"
        fullWidth
        sx={{ my: 2, bgcolor: 'background.paper' }}
      />

      {workoutSequence.length === 0 ? (
        <Typography variant="body2" color="text.secondary" align="center" sx={{ py: 2 }}>
          Add sessions from the library above to build your workout.
        </Typography>
      ) : (
        <>
          {workoutSequence.length > 1 && (
            <SessionSortMenu disabled={savingWorkout}
              onSort={sort => onReorderSessions(sortSessions(workoutSequence, sort))} />
          )}
          <List dense>
            {workoutSequence.map((sess, index) => {
              const sessionDuration = calculateSessionDuration(sess);
              const formattedSessionDuration = formatDuration(sessionDuration);
              const isDragOver = target === index;
              
              return (
                <ListItem
                  key={sess.instanceId || index}
                  {...dragProps(index)}
                  sx={{ 
                    opacity: source === index ? 0.5 : 1,
                    bgcolor: isDragOver ? 'action.selected' : 'background.paper',
                    mb: 1, 
                    borderRadius: 1,
                    flexDirection: 'column',
                    alignItems: 'stretch',
                    cursor: 'grab',
                    border: isDragOver ? '2px dashed' : '2px solid transparent',
                    borderColor: isDragOver ? 'primary.main' : 'transparent',
                    transition: 'all 0.2s ease',
                    '&:active': {
                      cursor: 'grabbing',
                    },
                    '&:hover': {
                      bgcolor: 'action.hover',
                    },
                  }}
                >
                  <Box sx={{ display: 'flex', alignItems: 'center', width: '100%', gap: 1 }}>
                    <ListItemText
                      primary={
                        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                          <Typography component="span" variant="body1">
                            {sess.name}
                          </Typography>
                          <Chip
                            label={formattedSessionDuration}
                            size="small"
                            variant="outlined"
                            sx={{ 
                              fontSize: '0.7rem',
                              height: 20,
                              '& .MuiChip-label': { px: 1 }
                            }}
                          />
                        
                        </Box>
                      }
                    />
                    
                    <ReorderButtons label={sess.name} index={index} count={workoutSequence.length}
                      busy={savingWorkout} onMove={offset => move(index, index + offset)} />
                      <IconButton 
                        aria-label={`Remove ${sess.name}`}
                        edge="end" 
                        onClick={() => onRemoveFromWorkout(sess.instanceId)}
                        sx={{ ml: 1 }}
                      >
                        <Delete />
                      </IconButton>
                  </Box>
                  {sess.description && (
                    <Typography variant="body2" sx={{ whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' }}>
                      {sess.description}
                    </Typography>
                  )}
                  <Box sx={{ display: 'flex', flexWrap: 'wrap' }}>
                    {sess.timers?.filter(needsGuide).map((timer, i) => (
                      <ExerciseGuide key={timer.id ?? i} timer={timer} />
                    ))}
                  </Box>
                </ListItem>
              );
            })}
          </List>
          
          {/* Summary Footer */}
          <Box
            sx={{
              display: 'flex',
              justifyContent: 'space-between',
              alignItems: 'center',
              mt: 1,
              pt: 2,
              borderTop: '1px solid',
              borderColor: 'divider',
              flexWrap: 'wrap',
              gap: 1,
            }}
          >
          </Box>
        </>
      )}

      <WorkoutActions
        selectedWorkoutId={selectedWorkoutId}
        workoutSequence={workoutSequence}
        savingWorkout={savingWorkout}
        onSaveWorkout={onSaveWorkout}
        onDeleteWorkout={onDeleteWorkout}
        onStartWorkout={onStartWorkout}
      />
    </Paper>
  );
}