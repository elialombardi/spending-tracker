import type { Action, Auction, Player, Round, Team, Tournament } from './api';

export const lineupRules = '11 starters: 1 G, 3-5 D, 2-5 M and 1-3 F. Up to 7 substitutes in priority order.';

export function errorMessage(error: unknown): string {
    if (error instanceof Error) return error.message;
    if (error && typeof error === 'object' && 'data' in error) {
        const data = error.data;
        if (typeof data === 'string') return data;
        if (data && typeof data === 'object') {
            if ('error' in data && typeof data.error === 'string') return data.error;
            if ('message' in data && typeof data.message === 'string') return data.message;
        }
    }
    return 'Unable to complete the request. Try again.';
}

export function jsonArray(raw: string): unknown[] {
    const data: unknown = JSON.parse(raw);
    if (!Array.isArray(data)) throw new Error('Paste a JSON array.');
    return data;
}

export type Move = { kind: 'bid'; lot: Auction; player: Player } | { kind: 'lineup'; round: Round };

export function aiPrompt(move: Move, team: Team, players: Record<number, Player>): string {
    const roster = team.roster.map(id => players[id]);
    const context = `You are making one Classic Serie A Fantacalcio decision. Roles: G goalkeeper, D defender, M midfielder, F forward. Your roster: ${JSON.stringify(roster)}.`;
    if (move.kind === 'bid') {
        return `${context}\nLot: ${JSON.stringify(move.player)}. Credits available: ${team.credits}. Current price: ${move.lot.bid}. Roster caps: 3 G, 8 D, 8 M, 6 F.\nReturn only JSON, no markdown. If bidding, use {"player":${move.player.id},"bid":INTEGER} with a bid above the current price and within budget. To pass, return {"player":${move.player.id},"bid":0}.`;
    }
    return `${context}\nChoose the lineup for Serie A round ${move.round.number}. ${lineupRules} Use only distinct IDs from your roster.\nReturn only JSON, no markdown, with this shape: {"round":${move.round.number},"starters":[PLAYER_IDS],"bench":[PLAYER_IDS]}.`;
}

function isID(value: unknown): value is number {
    return typeof value === 'number' && Number.isSafeInteger(value) && value > 0;
}

export function aiAction(raw: string, move: Move, team: number): Action | null {
    const text = raw.trim().replace(/^```(?:json)?\s*\n([\s\S]*?)\n```\s*$/i, '$1');
    const data: unknown = JSON.parse(text);
    if (data && typeof data === 'object') {
        if (move.kind === 'bid' && 'player' in data && data.player === move.lot.player && 'bid' in data) {
            if (data.bid === 0) return null;
            if (isID(data.bid)) return { kind: 'bid', player: data.player, team, bid: data.bid };
        }
        if (move.kind === 'lineup' && 'round' in data && data.round === move.round.number &&
            'starters' in data && Array.isArray(data.starters) && data.starters.every(isID) &&
            'bench' in data && Array.isArray(data.bench) && data.bench.every(isID)) {
            return { kind: 'lineup', round: data.round, team, starters: data.starters, bench: data.bench };
        }
    }
    throw new Error('The reply does not match the current lot or round and the requested JSON format.');
}

export function standings(game: Tournament['game']) {
    const rows = new Map(game.teams.map(team => [
        team.id, { team, points: 0, fantasy: 0, goalsFor: 0, goalsAgainst: 0, played: 0 },
    ]));
    for (const round of game.rounds) {
        for (const { home, away } of round.results ?? []) {
            for (const [score, opponent] of [[home, away], [away, home]] as const) {
                if (!score) continue;
                const row = rows.get(score.team);
                if (!row) continue;
                row.fantasy += score.points;
                if (!opponent) continue;
                row.played++;
                row.goalsFor += score.goals;
                row.goalsAgainst += opponent.goals;
                row.points += score.goals > opponent.goals ? 3 : score.goals === opponent.goals ? 1 : 0;
            }
        }
    }
    return [...rows.values()].sort((a, b) => b.points - a.points ||
        (b.goalsFor - b.goalsAgainst) - (a.goalsFor - a.goalsAgainst) ||
        b.fantasy - a.fantasy || a.team.id - b.team.id);
}
