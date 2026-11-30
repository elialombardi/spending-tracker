import { useState, type FormEvent, type ReactNode } from 'react';
import {
    Alert, Autocomplete, Box, Button, Checkbox, Chip, FormControlLabel, LinearProgress, MenuItem, Paper, Stack, Switch,
    Table, TableBody, TableCell, TableContainer, TableHead, TableRow, TextField, Typography,
} from '@mui/material';
import { skipToken } from '@reduxjs/toolkit/query';
import { Link, useParams } from 'react-router-dom';
import { useFantasyActionMutation, useFantasyTournamentQuery, type Action, type Lineup, type Player, type Round, type Team, type Tournament } from './api';
import { aiAction, aiPrompt, errorMessage, jsonArray, lineupRules, standings, type Move } from './game';

type Submit = (getAction: () => Action | null) => Promise<boolean>;

function ActionForm({ label, submit, action, busy, children, onSuccess }: {
    label: string;
    submit: Submit;
    action: (fields: FormData) => Action | null;
    busy: boolean;
    children?: ReactNode;
    onSuccess?: () => void;
}) {
    async function save(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const fields = new FormData(event.currentTarget);
        if (await submit(() => action(fields))) onSuccess?.();
    }

    return (
        <Stack component="form" onSubmit={save} spacing={1.5}>
            {children}
            <Button type="submit" variant="outlined" disabled={busy} sx={{ alignSelf: 'start' }}>{label}</Button>
        </Stack>
    );
}

function AIExchange({ move, team, players, submit, busy }: {
    move: Move; team: Team; players: Record<number, Player>; submit: Submit; busy: boolean;
}) {
    const [notice, setNotice] = useState('');
    const [copyError, setCopyError] = useState('');
    const [reply, setReply] = useState('');
    const prompt = aiPrompt(move, team, players);

    async function copy() {
        setNotice('');
        setCopyError('');
        try {
            await navigator.clipboard.writeText(prompt);
            setNotice('Prompt copied.');
        } catch {
            setCopyError('Clipboard unavailable. Select and copy the prompt text manually.');
        }
    }

    return (
        <Stack spacing={1.5} sx={{ mt: 2 }}>
            <Typography component="h3" variant="subtitle1">Play with an external AI</Typography>
            <Typography variant="body2">Paste this prompt into the AI website of your choice. Review the reply, then paste it here to submit the move for {team.name}.</Typography>
            <TextField label="Game prompt" multiline value={prompt} minRows={3} maxRows={8} slotProps={{ input: { readOnly: true } }} />
            <Button onClick={copy} sx={{ alignSelf: 'start' }}>Copy prompt</Button>
            {copyError && <Alert severity="warning">{copyError}</Alert>}
            {notice && <Alert severity="success">{notice}</Alert>}
            <ActionForm label="Apply AI reply" submit={submit} busy={busy} action={fields => {
                setNotice('');
                const action = aiAction(String(fields.get('reply')), move, team.id);
                if (!action) setNotice('AI passed. No bid was placed.');
                return action;
            }} onSuccess={() => setReply('')}>
                <TextField label="AI reply" name="reply" value={reply} onChange={event => setReply(event.target.value)} multiline required minRows={2} />
            </ActionForm>
        </Stack>
    );
}

function AuctionPanel({ tournament, team, submit, busy }: {
    tournament: Tournament; team: Team; submit: Submit; busy: boolean;
}) {
    const { game, organizer } = tournament;
    const [nominee, setNominee] = useState<Player | null>(null);
    const lot = game.auction;
    const available = Object.values(game.players).filter(p => !game.teams.some(t => t.roster.includes(p.id)));
    if (game.rounds.length) return null;
    return (
        <Paper sx={{ p: 2 }}>
            <Stack spacing={2}>
                <Typography component="h2" variant="h6">Auction</Typography>
                {lot ? (
                    <>
                        <Typography>
                            {game.players[lot.player].name} ({game.players[lot.player].role}) · {lot.bid
                                ? `${lot.bid} credits, ${game.teams.find(t => t.id === lot.team)?.name}`
                                : 'no bids yet'}
                        </Typography>
                        <ActionForm label={`Bid for ${team.name}`} submit={submit} busy={busy}
                            action={fields => ({ kind: 'bid', player: lot.player, team: team.id, bid: Number(fields.get('bid')) })}>
                            <TextField label="Bid credits" name="bid" type="number" required
                                slotProps={{ htmlInput: { min: lot.bid + 1, max: team.credits, step: 1 } }} />
                        </ActionForm>
                        {organizer && <Button disabled={busy} onClick={() => submit(() => ({ kind: 'close', player: lot.player, bid: lot.bid }))}>
                            {lot.bid ? 'Award player and close lot' : 'Close lot without a sale'}
                        </Button>}
                        <AIExchange key={`${lot.player}:${team.id}`} move={{ kind: 'bid', lot, player: game.players[lot.player] }}
                            team={team} players={game.players} submit={submit} busy={busy} />
                    </>
                ) : (
                    <>
                        <Typography color="text.secondary">No player is up for bidding.</Typography>
                        {organizer && available.length > 0 && (
                            <ActionForm label="Open lot" submit={submit} busy={busy || !nominee}
                                action={() => nominee && ({ kind: 'nominate', player: nominee.id })} onSuccess={() => setNominee(null)}>
                                <Autocomplete options={available} value={nominee} onChange={(_, player) => setNominee(player)}
                                    isOptionEqualToValue={(a, b) => a.id === b.id}
                                    getOptionLabel={p => `${p.name} · ${p.role} · #${p.id}`}
                                    renderInput={params => <TextField {...params} label="Player to auction" />} />
                            </ActionForm>
                        )}
                    </>
                )}
            </Stack>
        </Paper>
    );
}

function LineupEditor({ round, team, players, submit, busy }: {
    round: Round; team: Team; players: Record<number, Player>; submit: Submit; busy: boolean;
}) {
    const [draft, setDraft] = useState<Lineup>(round.lineups[team.id] ?? { starters: [], bench: [] });
    const [saved, setSaved] = useState(false);
    function toggle(id: number, group: keyof Lineup) {
        setSaved(false);
        setDraft(current => {
            const other = group === 'bench' ? 'starters' : 'bench';
            const ids = current[group].includes(id) ? current[group].filter(p => p !== id) : [...current[group], id];
            return {
                ...current,
                [group]: ids,
                [other]: current[other].filter(p => p !== id),
            };
        });
    }
    return (
        <Stack spacing={1.5}>
            <Typography>{lineupRules} Click bench selections in the order you want them used.</Typography>
            {team.roster.map(id => (
                <Stack key={id} direction="row" sx={{ flexWrap: 'wrap', alignItems: 'center' }}>
                    <Typography sx={{ minWidth: 180 }}>{players[id].name} ({players[id].role})</Typography>
                    <FormControlLabel label="Start" control={<Checkbox checked={draft.starters.includes(id)} onChange={() => toggle(id, 'starters')} />} />
                    <FormControlLabel label={draft.bench.includes(id) ? `Bench #${draft.bench.indexOf(id) + 1}` : 'Bench'}
                        control={<Checkbox checked={draft.bench.includes(id)} onChange={() => toggle(id, 'bench')} />} />
                </Stack>
            ))}
            <Typography>{draft.starters.length}/11 starters · {draft.bench.length}/7 substitutes</Typography>
            <Button variant="outlined" disabled={busy} onClick={async () => setSaved(await submit(() => ({ kind: 'lineup', team: team.id, round: round.number, ...draft })))}
                sx={{ alignSelf: 'start' }}>Save lineup for {team.name}</Button>
            {saved && <Alert severity="success">Lineup saved.</Alert>}
        </Stack>
    );
}

function RoundPanel({ round, team, tournament, submit, busy }: {
    round: Round; team: Team; tournament: Tournament; submit: Submit; busy: boolean;
}) {
    const { game, organizer, autoScore, feedAvailable } = tournament;
    const open = Date.parse(tournament.serverTime) < Date.parse(round.deadline);
    const name = (id: number) => game.teams.find(t => t.id === id)?.name;
    const lineup = round.lineups[team.id];
    return (
        <>
            <Typography>Lineup deadline: {new Date(round.deadline).toLocaleString()}</Typography>
            {open ? (
                <>
                    <LineupEditor key={`${team.id}:${JSON.stringify(lineup)}`} round={round} team={team} players={game.players} submit={submit} busy={busy} />
                    <AIExchange key={team.id} move={{ kind: 'lineup', round }} team={team} players={game.players} submit={submit} busy={busy} />
                </>
            ) : (
                <>
                    <Typography>{lineup ? `Lineup locked for ${team.name}.` : `No lineup submitted for ${team.name}.`}</Typography>
                    {round.results?.length ? (
                        <>
                            <Typography color="text.secondary">Published from {round.source === 'manual' ? 'manual ratings' : 'API-Football'}.</Typography>
                            {round.results.map(({ home, away }) => (
                                <Typography key={home.team}>
                                    {away
                                        ? `${name(home.team)} ${home.goals}–${away.goals} ${name(away.team)} (${home.points} / ${away.points} fantasy points)`
                                        : `${name(home.team)}: ${home.points} fantasy points (${game.teams.length === 1 ? 'solo' : 'bye'})`}
                                </Typography>
                            ))}
                        </>
                    ) : <Alert severity="info">{autoScore && feedAvailable ? 'Waiting for complete Serie A ratings or an organizer import.' : 'Waiting for the organizer to import ratings.'}</Alert>}
                    {organizer && (
                        <ActionForm label={round.source ? 'Replace round ratings' : 'Publish round results'} submit={submit} busy={busy}
                            action={fields => ({ kind: 'ratings', round: round.number, ratings: jsonArray(String(fields.get('ratings'))) })}>
                            <TextField label="Complete round ratings JSON" name="ratings" multiline required minRows={3} maxRows={8}
                                helperText={'Example: [{"id":101,"rating":6.5,"goals":1}]. Omitted players count as unrated. See Rules for all rating fields.'} />
                        </ActionForm>
                    )}
                </>
            )}
        </>
    );
}

function GameView({ tournament, tournamentError, refresh }: {
    tournament: Tournament; tournamentError: unknown; refresh: () => Promise<unknown>;
}) {
    const { game, organizer } = tournament;
    const [save, mutation] = useFantasyActionMutation();
    const [error, setError] = useState('');
    const [refreshingAction, setRefreshingAction] = useState(false);
    const [actor, setActor] = useState(tournament.myTeam);
    const [selectedRound, setSelectedRound] = useState<number>();
    const round = game.rounds.find(r => r.number === selectedRound) ?? game.rounds.at(-1);
    const team = game.teams.find(t => t.id === actor) ?? game.teams[0];
    const busy = mutation.isLoading || refreshingAction;
    const submit: Submit = async getAction => {
        setError('');
        try {
            const body = getAction();
            if (!body) return true;
            setRefreshingAction(true);
            await save({ id: tournament.id, body }).unwrap();
            await refresh();
            if (body.kind === 'round') setSelectedRound(body.round);
            return true;
        } catch (err) {
            setError(errorMessage(err));
            return false;
        } finally {
            setRefreshingAction(false);
        }
    };

    return (
        <Stack spacing={2}>
            <Typography component="h1" variant="h4">{tournament.name}</Typography>
            <Typography>Serie A {tournament.season}/{tournament.season + 1} · {tournament.autoScore && tournament.feedAvailable ? 'Daily API-Football sync enabled' : 'Manual ratings mode'}</Typography>
            {organizer && (tournament.feedAvailable || tournament.autoScore) && (
                <FormControlLabel label="Use API-Football ratings (catalog IDs must match)"
                    control={<Switch checked={tournament.autoScore} disabled={busy || (!tournament.feedAvailable && !tournament.autoScore)}
                        onChange={(_, enabled) => submit(() => ({ kind: 'auto-score', enabled }))} />} />
            )}
            {tournament.invite && (
                <TextField label="Invite code" value={tournament.invite} slotProps={{ input: { readOnly: true } }}
                    helperText="Share this with friends who have app accounts. Joining closes when the first auction lot opens." />
            )}
            {error && <Alert severity="error">{error}</Alert>}
            {!!tournamentError && <Alert severity="error">{errorMessage(tournamentError)}</Alert>}
            {organizer && game.teams.some(t => t.bot) && (
                <TextField label="Act as team" select value={team.id} onChange={event => setActor(Number(event.target.value))}>
                    {game.teams.filter(t => t.id === tournament.myTeam || t.bot).map(t => (
                        <MenuItem key={t.id} value={t.id}>{t.name}{t.bot ? ' (AI bot)' : ' (you)'}</MenuItem>
                    ))}
                </TextField>
            )}
            {organizer && !game.rounds.length && (
                <Paper sx={{ p: 2 }}>
                    <Stack spacing={2}>
                        <Typography component="h2" variant="h6">Tournament setup</Typography>
                        {!game.started && <ActionForm label="Add AI bot" submit={submit} busy={busy}
                            action={fields => ({ kind: 'bot', name: String(fields.get('name')) })}>
                            <TextField label="Bot team name" name="name" required />
                        </ActionForm>}
                        <ActionForm label="Import players" submit={submit} busy={busy}
                            action={fields => ({ kind: 'players', players: jsonArray(String(fields.get('players'))) })}>
                            <TextField label="Player catalog JSON" name="players" multiline required minRows={3} maxRows={8}
                                helperText={'Example: [{"id":101,"name":"Example player","role":"F"}]. Use API-Football player IDs for automatic scoring.'} />
                        </ActionForm>
                    </Stack>
                </Paper>
            )}
            <AuctionPanel tournament={tournament} team={team} submit={submit} busy={busy} />
            <Paper sx={{ p: 2 }}>
                <Stack spacing={1}>
                    <Typography component="h2" variant="h6">Teams and rosters</Typography>
                    {game.teams.map(t => (
                        <Box key={t.id}>
                            <Typography variant="subtitle1">{t.name}{t.bot ? ' (AI bot)' : ''} · {t.credits} credits · {t.roster.length} players</Typography>
                            <Stack direction="row" sx={{ flexWrap: 'wrap', gap: 0.5 }}>
                                {t.roster.map(id => <Chip key={id} size="small" label={`${game.players[id].name} · ${game.players[id].role}`} />)}
                            </Stack>
                        </Box>
                    ))}
                </Stack>
            </Paper>
            <Paper sx={{ p: 2 }}>
                <Stack spacing={2}>
                    <Typography component="h2" variant="h6">Rounds</Typography>
                    {round ? (
                        <>
                            <TextField label="Serie A round" select value={round.number} onChange={event => setSelectedRound(Number(event.target.value))}>
                                {game.rounds.map(r => <MenuItem key={r.number} value={r.number}>Round {r.number}</MenuItem>)}
                            </TextField>
                            <RoundPanel key={round.number} round={round} team={team} tournament={tournament} submit={submit} busy={busy} />
                        </>
                    ) : <Typography>No rounds open yet.</Typography>}
                    {organizer && (
                        <ActionForm label="Open round" submit={submit} busy={busy} action={fields => ({
                            kind: 'round', round: Number(fields.get('round')), deadline: new Date(String(fields.get('deadline'))).toISOString(),
                        })}>
                            <TextField label="Round number to open" name="round" type="number" required slotProps={{ htmlInput: { min: 1, max: 38 } }} />
                            <TextField label="Lineup deadline (local time)" name="deadline" type="datetime-local" required slotProps={{ inputLabel: { shrink: true } }}
                                helperText="Use the first Serie A kickoff. Opening the first round ends the auction." />
                        </ActionForm>
                    )}
                </Stack>
            </Paper>
            <TableContainer component={Paper}>
                <Table size="small" aria-label="Tournament standings">
                    <caption>Standings</caption>
                    <TableHead><TableRow>{['Team', 'Played', 'League pts', 'Goal diff.', 'Fantasy pts'].map(label => (
                        <TableCell key={label} align={label === 'Team' ? 'left' : 'right'}>{label}</TableCell>
                    ))}</TableRow></TableHead>
                    <TableBody>{standings(game).map(row => (
                        <TableRow key={row.team.id}>
                            <TableCell component="th" scope="row">{row.team.name}</TableCell>
                            <TableCell align="right">{row.played}</TableCell>
                            <TableCell align="right">{row.points}</TableCell>
                            <TableCell align="right">{row.goalsFor - row.goalsAgainst}</TableCell>
                            <TableCell align="right">{row.fantasy.toFixed(2)}</TableCell>
                        </TableRow>
                    ))}</TableBody>
                </Table>
            </TableContainer>
        </Stack>
    );
}

export default function TournamentPage() {
    const id = Number(useParams().id);
    const valid = Number.isSafeInteger(id) && id > 0;
    const query = useFantasyTournamentQuery(valid ? id : skipToken, { pollingInterval: 10000, refetchOnMountOrArgChange: true });
    return (
        <Stack spacing={2} sx={{ maxWidth: 960, mx: 'auto' }}>
            <Stack direction="row" spacing={1}>
                <Button component={Link} to="/fantacalcio">Your tournaments</Button>
                <Button component={Link} to="/fantacalcio/rules">Rules</Button>
                {valid && <Button onClick={query.refetch} disabled={query.isFetching}>Refresh</Button>}
            </Stack>
            {query.isLoading && <LinearProgress aria-label="Loading tournament" />}
            {!valid && <Alert severity="error">Invalid tournament ID.</Alert>}
            {!query.currentData && query.error && <Alert severity="error">{errorMessage(query.error)}</Alert>}
            {query.currentData && <GameView key={id} tournament={query.currentData} tournamentError={query.error} refresh={query.refetch} />}
        </Stack>
    );
}
