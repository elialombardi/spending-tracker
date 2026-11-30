import { useState, type FormEvent } from 'react';
import { Alert, Button, LinearProgress, Paper, Stack, TextField, Typography } from '@mui/material';
import { Link, useNavigate } from 'react-router-dom';
import { useCreateFantasyTournamentMutation, useFantasyTournamentsQuery, useJoinFantasyTournamentMutation } from './api';
import { errorMessage } from './game';

export default function FantacalcioPage() {
    const navigate = useNavigate();
    const tournaments = useFantasyTournamentsQuery(undefined, { refetchOnMountOrArgChange: true });
    const [create, creating] = useCreateFantasyTournamentMutation();
    const [join, joining] = useJoinFantasyTournamentMutation();
    const [error, setError] = useState('');
    const [season] = useState(() => {
        const now = new Date();
        return now.getFullYear() - (now.getMonth() < 7 ? 1 : 0);
    });

    async function submit(event: FormEvent<HTMLFormElement>, mode: 'create' | 'join') {
        event.preventDefault();
        const fields = new FormData(event.currentTarget);
        const name = String(fields.get('name'));
        setError('');
        try {
            const result = mode === 'create'
                ? await create({ name, teamName: String(fields.get('teamName')), season: Number(fields.get('season')), budget: Number(fields.get('budget')) }).unwrap()
                : await join({ name, code: String(fields.get('code')) }).unwrap();
            navigate(`/fantacalcio/${result.id}`);
        } catch (err) {
            setError(errorMessage(err));
        }
    }

    return (
        <Stack spacing={2} sx={{ maxWidth: 960, mx: 'auto' }}>
            <Typography variant="h4" component="h1">Fantacalcio</Typography>
            <Typography>Run a Classic Serie A fantasy league with friends, AI teams, or on your own.</Typography>
            <Button component={Link} to="/fantacalcio/rules" sx={{ alignSelf: 'start' }}>Read the rules</Button>
            {error && <Alert severity="error">{error}</Alert>}
            {tournaments.error && <Alert severity="error" action={<Button onClick={tournaments.refetch}>Retry</Button>}>{errorMessage(tournaments.error)}</Alert>}
            <Typography variant="h6" component="h2">Your tournaments</Typography>
            {tournaments.isLoading && <LinearProgress aria-label="Loading tournaments" />}
            {tournaments.data?.length === 0 && <Typography>No tournaments yet.</Typography>}
            {tournaments.data?.map(t => (
                <Button key={t.id} component={Link} variant="outlined" to={`/fantacalcio/${t.id}`} sx={{ justifyContent: 'start' }}>
                    {t.name} · {t.season}/{t.season + 1}
                </Button>
            ))}
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2}>
                <Paper component="form" onSubmit={(event: FormEvent<HTMLFormElement>) => submit(event, 'create')} sx={{ p: 2, flex: 1 }}>
                    <Stack spacing={2}>
                        <Typography variant="h6" component="h2">Create a tournament</Typography>
                        <TextField name="name" label="Tournament name" required />
                        <TextField name="teamName" label="Your team name" required />
                        <TextField name="season" label="Serie A season start year" type="number" defaultValue={season} required />
                        <TextField name="budget" label="Credits per team" type="number" defaultValue={500} required />
                        <Button type="submit" variant="contained" disabled={creating.isLoading || joining.isLoading}>Create tournament</Button>
                    </Stack>
                </Paper>
                <Paper component="form" onSubmit={(event: FormEvent<HTMLFormElement>) => submit(event, 'join')} sx={{ p: 2, flex: 1 }}>
                    <Stack spacing={2}>
                        <Typography variant="h6" component="h2">Join a tournament</Typography>
                        <TextField name="code" label="Invite code" required />
                        <TextField name="name" label="Your team name" required />
                        <Button type="submit" variant="contained" disabled={creating.isLoading || joining.isLoading}>Join tournament</Button>
                    </Stack>
                </Paper>
            </Stack>
        </Stack>
    );
}
