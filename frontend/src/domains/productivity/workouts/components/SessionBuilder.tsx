// components/SessionBuilder.jsx
import  { useState, useEffect } from 'react';
import { Grid, CircularProgress, Box, Alert } from '@mui/material';
import { workoutsApi } from '../api';

import WorkoutHeader from './WorkoutHeader';
import WorkoutImportDialog from './WorkoutImportDialog';
import type { ImportedWorkout, Session, Workout } from '../types';
import SessionFormModal from './SessionFormModal';
import SessionLibrary from './SessionLibrary';
import WorkoutAssembly from './WorkoutAssembly';

async function loadLibrary() {
  const sessions: Session[] = [];
  for (let page = 1; ; page++) {
    const result = await workoutsApi.listSessions({ page, limit: 100 });
    if (!result) throw new Error('Failed to load the session library');
    sessions.push(...result.data);
    if (page >= result.meta.totalPages) return sessions;
  }
}

export default function SessionBuilder({ onStartWorkout }) {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [workouts, setWorkouts] = useState([]);

  // Active Workout State
  const [selectedWorkoutId, setSelectedWorkoutId] = useState<number | ''>('');
  const [workoutName, setWorkoutName] = useState('My Custom Workout');
  const [workoutSequence, setWorkoutSequence] = useState([]);

  // Async States
  const [loading, setLoading] = useState(true);
  const [savingWorkout, setSavingWorkout] = useState(false);
  const [error, setError] = useState(null);

  // Modal State
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);
  const [editingSession, setEditingSession] = useState(null);

  useEffect(() => {
    let isMounted = true;

    async function loadData() {
      try {
        setLoading(true);
        const [sessionsRes, workoutsRes] = await Promise.all([
          loadLibrary(),
          workoutsApi.listWorkouts
            ? workoutsApi.listWorkouts()
            : Promise.resolve({ data: [] }),
        ]);

        if (isMounted) {
          setSessions(sessionsRes);
          setWorkouts(workoutsRes?.data || []);
        }
      } catch (err) {
        if (isMounted) {
          setError(err.message || 'Failed to load initial data');
        }
      } finally {
        if (isMounted) setLoading(false);
      }
    }

    loadData();
    return () => {
      isMounted = false;
    };
  }, []);

  const loadWorkout = (workout: Workout) => {
    setSelectedWorkoutId(workout.id);
    setWorkoutName(workout.name);
    setWorkoutSequence((workout.sessions || []).map((s, index) => ({
      ...s,
      instanceId: `${s.id}-${Date.now()}-${index}`,
    })));
  };

  const handleImport = (workout: ImportedWorkout) => {
    setWorkouts((prev) => [workout, ...prev]);
    setSessions((prev) => [...workout.sessions].reverse().concat(prev));
    loadWorkout(workout);
    setError(null);
    setImportOpen(false);
  };

  const handleSelectWorkout = (workoutId) => {
    setSelectedWorkoutId(workoutId);
    if (!workoutId) {
      setWorkoutName('My Custom Workout');
      setWorkoutSequence([]);
      return;
    }

    const found = workouts.find((w) => w.id === workoutId);
    if (found) loadWorkout(found);
  };

  // --- Session Modal Handlers ---
  const handleOpenCreateModal = () => {
    setEditingSession(null);
    setIsModalOpen(true);
  };

  const handleOpenEditModal = (sessionToEdit) => {
    setEditingSession(sessionToEdit);
    setIsModalOpen(true);
  };

  const handleCloseModal = () => {
    setIsModalOpen(false);
    setEditingSession(null);
  };

  const handleSaveSession = (savedSession) => {
    const updateSession = (session) => session.id === savedSession.id
      ? { ...savedSession, instanceId: session.instanceId }
      : session;
    setWorkoutSequence(prev => prev.map(updateSession));
    setWorkouts(prev => prev.map(workout => ({
      ...workout, sessions: workout.sessions?.map(updateSession),
    })));
    setSessions((prev) => {
      const exists = prev.some((s) => s.id === savedSession.id);
      if (exists) {
        return prev.map((s) => (s.id === savedSession.id ? savedSession : s));
      }
      return [savedSession, ...prev];
    });
    handleCloseModal();
  };

  // --- Workout Sequence Handlers ---
  const handleAddToWorkout = (session) => {
    setWorkoutSequence((prev) => [
      ...prev,
      { ...session, instanceId: `${session.id}-${Date.now()}` },
    ]);
  };

  const handleRemoveFromWorkout = (instanceId) => {
    setWorkoutSequence((prev) =>
      prev.filter((s) => s.instanceId !== instanceId)
    );
  };

  // --- Workout API Handlers ---
  const handleSaveWorkout = async () => {
    if (workoutSequence.length === 0) {
      setError('Please add at least one session to the workout.');
      return;
    }

    const sessionIds = workoutSequence.map((s) => s.id);
    setSavingWorkout(true);
    setError(null);

    try {
      if (selectedWorkoutId) {
        const updated = await workoutsApi.updateWorkout(selectedWorkoutId, {
          name: workoutName,
          sessionIds,
        });
        setWorkouts((prev) =>
          prev.map((w) => (w.id === selectedWorkoutId ? updated : w))
        );
      } else {
        const created = await workoutsApi.createWorkout({
          name: workoutName,
          sessionIds,
        });
        setWorkouts((prev) => [created, ...prev]);
        setSelectedWorkoutId(created.id);
      }
    } catch (err) {
      setError(err.message || 'Failed to save workout');
    } finally {
      setSavingWorkout(false);
    }
  };

  const handleDeleteWorkout = async () => {
    if (!selectedWorkoutId) return;

    try {
      setSavingWorkout(true);
      await workoutsApi.deleteWorkout(selectedWorkoutId);
      setWorkouts((prev) => prev.filter((w) => w.id !== selectedWorkoutId));
      handleSelectWorkout('');
    } catch (err) {
      setError(err.message || 'Failed to delete workout');
    } finally {
      setSavingWorkout(false);
    }
  };

  const handleStart = async () => {
    if (workoutSequence.length === 0) return;

    try {
      setLoading(true);
      const sessionIds = workoutSequence.map((s) => s.id);

      const targetWorkout = selectedWorkoutId
        ? await workoutsApi.updateWorkout(selectedWorkoutId, {
          name: workoutName,
          sessionIds,
        })
        : await workoutsApi.createWorkout({
          name: workoutName,
          sessionIds,
        });

      onStartWorkout(targetWorkout);
    } catch (err) {
      setError(err.message || 'Failed to start workout');
    } finally {
      setLoading(false);
    }
  };

  if (loading && sessions.length === 0) {
    return (
      <Box  sx={{ display: "flex" }} >
        <CircularProgress />
      </Box>
    );
  }

  return (
    <Box>
      <WorkoutHeader
        selectedWorkoutId={selectedWorkoutId}
        workouts={workouts}
        onSelectWorkout={handleSelectWorkout}
        onOpenCreateModal={handleOpenCreateModal}
        onImport={() => setImportOpen(true)}
        importDisabled={savingWorkout || loading}
      />
      {importOpen && (
        <WorkoutImportDialog onClose={() => setImportOpen(false)} onImported={handleImport} />
      )}

      {error && (
        <Alert severity="error" onClose={() => setError(null)} sx={{ mb: 3 }}>
          {error}
        </Alert>
      )}

      <Grid container>
        {/* Left Column: Sessions */}
        <Grid   size={{ xs: 12, md: 6 }}>
          <SessionLibrary
            sessions={sessions}
            onReorder={setSessions}
            onAddToWorkout={handleAddToWorkout}
            onDeleteSession={(deletedId) =>
              setSessions((prev) => prev.filter((s) => s.id !== deletedId))
            }
            onEditSession={(editedId) => {
              const localSession = sessions.find((s) => s.id === editedId);
              if (localSession) {
                handleOpenEditModal(localSession);
              } else {
                workoutsApi.getSession(editedId).then(handleOpenEditModal);
              }
            }}
          />
        </Grid>

        {/* Right Column: Workout Workspace */}

        <WorkoutAssembly
          workoutName={workoutName}
          onWorkoutNameChange={setWorkoutName}
          workoutSequence={workoutSequence}
          onRemoveFromWorkout={handleRemoveFromWorkout}
          onStartWorkout={handleStart}
          selectedWorkoutId={selectedWorkoutId}
          savingWorkout={savingWorkout}
          onSaveWorkout={handleSaveWorkout}
          onDeleteWorkout={handleDeleteWorkout}
          onReorderSessions={setWorkoutSequence}
        />
      </Grid>

      <SessionFormModal
        open={isModalOpen}
        onClose={handleCloseModal}
        onSaveSession={handleSaveSession}
        initialData={editingSession}
      />
    </Box>
  );
}