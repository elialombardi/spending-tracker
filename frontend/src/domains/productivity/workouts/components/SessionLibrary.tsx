// components/SessionLibrary.jsx
import { useState, useMemo } from 'react';
import { Alert, Box, Button, Card, CardContent, List, Paper, Typography, Stack } from '@mui/material';
import Add from '@mui/icons-material/Add';
import Delete from '@mui/icons-material/Delete';
import Pencil from '@mui/icons-material/Edit';
import RepeatIcon from '@mui/icons-material/Repeat';
import FitnessCenterIcon from '@mui/icons-material/FitnessCenter';
import TimerIcon from '@mui/icons-material/Timer';
import AccessTimeIcon from '@mui/icons-material/AccessTime';
import { workoutsApi } from '../api';
import ReorderButtons from '../../../../shared/ui/ReorderButtons';
import { calculateSessionDuration, moveSession, sortSessions, type SessionSort } from '../sessionOrder';
import SessionSortMenu from './SessionSortMenu';
import { useSessionDrag } from './useSessionDrag';
import type { Session } from '../types';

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

interface Props {
  sessions: Session[];
  onReorder: (update: (current: Session[]) => Session[]) => void;
  onAddToWorkout: (session: Session) => void;
  onDeleteSession: (id: number) => void;
  onEditSession: (id: number) => void;
}

export default function SessionLibrary({ sessions, onReorder, onAddToWorkout, onDeleteSession, onEditSession }: Props) {
  const [deletingId, setDeletingId] = useState(null);
  const [view, setView] = useState<SessionSort | 'manual'>('manual');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const busy = saving || deletingId !== null;
  const manual = view === 'manual';
  const visible = useMemo(() => view === 'manual' ? sessions : sortSessions(sessions, view), [sessions, view]);

  const move = async (from: number, to: number) => {
    setSaving(true);
    setError(null);
    try {
      const ids = moveSession(sessions, from, to).map(session => {
        if (!session.id) throw new Error('Save sessions before reordering.');
        return session.id;
      });
      await workoutsApi.reorderSessions(ids);
      const ranks = new Map(ids.map((id, index) => [id, index]));
      onReorder(current => [...current].sort((a, b) => (ranks.get(a.id) ?? -1) - (ranks.get(b.id) ?? -1)));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save library order.');
    } finally {
      setSaving(false);
    }
  };
  const { dragProps, source, target } = useSessionDrag(move, busy || !manual || sessions.length < 2);

  const handleDelete = async (id) => {
    try {
      setDeletingId(id);
      await workoutsApi.deleteSession(id);
      if (onDeleteSession) onDeleteSession(id);
    } catch (err) {
      console.error('Failed to delete session:', err);
    } finally {
      setDeletingId(null);
    }
  };

  const handleEdit = (id) => {
    if (onEditSession) onEditSession(id);
  };

  return (
    <Paper sx={{ p: { xs: 1.5, sm: 2 }, width: '100%' }} elevation={2}>
      <Typography variant="h6" gutterBottom  sx={{ fontWeight: "bold" }}>
        Session Library
      </Typography>
      {sessions.length > 1 && (
        <Box sx={{ mb: 1 }}>
          <SessionSortMenu view={view} onSort={setView} onManual={() => setView('manual')} disabled={busy} />
          <Typography variant="caption" sx={{ display: 'block' }} color="text.secondary">
            {saving ? 'Saving order...' : manual ? 'Manual moves save for everyone.' : 'Only your view is sorted.'}
          </Typography>
        </Box>
      )}
      {error && <Alert severity="error" onClose={() => setError(null)}>{error}</Alert>}
      <List dense disablePadding>
        {visible.map((sess, index) => (
          <Card key={sess.id} variant="outlined" {...dragProps(index)} sx={{
            mb: 1, width: '100%', opacity: source === index ? 0.5 : 1,
            cursor: manual && !busy && sessions.length > 1 ? 'grab' : 'default',
            borderColor: target === index ? 'primary.main' : 'divider',
          }}>
            <CardContent sx={{ p: 1.5, '&:last-child': { pb: 1.5 } }}>
              <Box
                sx={{
                  display: 'flex',
                  flexDirection: { xs: 'column', sm: 'row' },
                  justifyContent: 'space-between',
                  alignItems: { xs: 'flex-start', sm: 'center' },
                  gap: 1.5,
                  width: '100%'
                }}
              >
                {/* Session Details */}
                <Box sx={{ flex: 1, minWidth: 0 }}>
                  <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, flexWrap: 'wrap' }}>
                    <Typography variant="subtitle1"  noWrap sx={{ fontWeight: "bold" }}>
                      {sess.name}
                    </Typography>
                    {/* Total Duration Badge */}
                    <Box
                      sx={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 0.5,
                        bgcolor: 'primary.main',
                        color: 'white',
                        px: 1.5,
                        py: 0.5,
                        borderRadius: 2,
                        fontSize: '0.75rem',
                        fontWeight: 700,
                      }}
                    >
                      <AccessTimeIcon sx={{ fontSize: '0.9rem' }} />
                      {formatDuration(calculateSessionDuration(sess))}
                    </Box>
                  </Box>
                  
                  <Stack direction="row" spacing={1} sx={{ flexWrap: 'wrap', gap: 1, mt: 0.5 }}>
                    {/* Cycles */}
                    <Box
                      sx={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 0.5,
                        bgcolor: 'action.hover',
                        px: 1,
                        py: 0.25,
                        borderRadius: 1,
                        color: 'text.secondary'
                      }}
                    >
                      <RepeatIcon sx={{ fontSize: '1rem' }} />
                      <Typography variant="caption"  sx={{ fontWeight: "600" }}>{sess.cycles}</Typography>
                    </Box>

                    {/* Rounds */}
                    <Box
                      sx={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 0.5,
                        bgcolor: 'action.hover',
                        px: 1,
                        py: 0.25,
                        borderRadius: 1,
                        color: 'text.secondary'
                      }}
                    >
                      <FitnessCenterIcon sx={{ fontSize: '1rem' }} />
                      <Typography variant="caption"  sx={{ fontWeight: "600" }}>{sess.rounds}</Typography>
                    </Box>

                    {/* Timers */}
                    <Box
                      sx={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 0.5,
                        bgcolor: 'action.hover',
                        px: 1,
                        py: 0.25,
                        borderRadius: 1,
                        color: 'text.secondary'
                      }}
                    >
                      <TimerIcon sx={{ fontSize: '1rem' }} />
                      <Typography variant="caption"  sx={{ fontWeight: "600" }}>{sess.timers?.length || 0}</Typography>
                    </Box>

                    {/* Per Round Duration */}
                    <Box
                      sx={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 0.5,
                        bgcolor: 'action.hover',
                        px: 1,
                        py: 0.25,
                        borderRadius: 1,
                        color: 'text.secondary'
                      }}
                    >
                      <AccessTimeIcon sx={{ fontSize: '0.9rem' }} />
                      <Typography variant="caption"  sx={{ fontWeight: "600" }}>
                        {formatDuration(
                          sess.timers?.reduce((sum, t) => sum + (t.duration || 0), 0) || 0
                        )}/round
                      </Typography>
                    </Box>
                  </Stack>
                </Box>

                {/* Actions Row */}
                <Box
                  sx={{
                    display: 'flex',
                    gap: 1,
                    alignItems: 'center',
                    alignSelf: { xs: 'flex-end', sm: 'center' },
                    flexWrap: 'wrap',
                  }}
                >
                  {manual && (
                    <ReorderButtons label={sess.name} index={index} count={sessions.length} busy={busy}
                      onMove={offset => move(index, index + offset)} />
                  )}
                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Pencil />}
                    onClick={() => handleEdit(sess.id)}
                  >
                    Edit
                  </Button>

                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Delete />}
                    color="error"
                    disabled={busy}
                    onClick={() => handleDelete(sess.id)}
                  >
                    Delete
                  </Button>
                  <Button
                    size="small"
                    variant="outlined"
                    startIcon={<Add />}
                    onClick={() => onAddToWorkout(sess)}
                  >
                    Add
                  </Button>
                </Box>
              </Box>
            </CardContent>
          </Card>
        ))}
      </List>
    </Paper>
  );
}