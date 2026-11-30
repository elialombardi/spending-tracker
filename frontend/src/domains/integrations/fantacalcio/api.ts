import { baseApi } from '../../../shared/api/baseApi';

export type Player = { id: number; name: string; role: 'G' | 'D' | 'M' | 'F' };
export type Team = { id: number; name: string; credits: number; roster: number[]; bot: boolean };
export type Lineup = { starters: number[]; bench: number[] };
export type Auction = { player: number; team: number; bid: number };
type Score = { team: number; goals: number; points: number };
export type Round = {
    number: number;
    deadline: string;
    lineups: Record<number, Lineup>;
    source?: 'manual' | 'api-football';
    results?: { home: Score; away?: Score }[];
};
type Summary = { id: number; name: string; season: number };
export type Tournament = Summary & {
    organizer: boolean;
    invite?: string;
    myTeam: number;
    autoScore: boolean;
    feedAvailable: boolean;
    serverTime: string;
    game: { players: Record<number, Player>; teams: Team[]; auction: Auction | null; started: boolean; rounds: Round[] };
};
export type Action =
    | { kind: 'players'; players: unknown[] }
    | { kind: 'bot'; name: string }
    | { kind: 'nominate'; player: number }
    | { kind: 'bid'; player: number; team: number; bid: number }
    | { kind: 'close'; player: number; bid: number }
    | { kind: 'round'; round: number; deadline: string }
    | ({ kind: 'lineup'; round: number; team: number } & Lineup)
    | { kind: 'ratings'; round: number; ratings: unknown[] }
    | { kind: 'auto-score'; enabled: boolean };

const api = baseApi.injectEndpoints({
    endpoints: build => ({
        fantasyTournaments: build.query<Summary[], void>({ query: () => '/fantacalcio' }),
        fantasyTournament: build.query<Tournament, number>({ query: id => `/fantacalcio/${id}` }),
        createFantasyTournament: build.mutation<{ id: number }, { name: string; teamName: string; budget: number; season: number }>({
            query: body => ({ url: '/fantacalcio', method: 'POST', body }),
        }),
        joinFantasyTournament: build.mutation<{ id: number }, { name: string; code: string }>({
            query: body => ({ url: '/fantacalcio/join', method: 'POST', body }),
        }),
        fantasyAction: build.mutation<void, { id: number; body: Action }>({
            query: ({ id, body }) => ({ url: `/fantacalcio/${id}/actions`, method: 'POST', body }),
        }),
    }),
});

export const {
    useFantasyTournamentsQuery, useFantasyTournamentQuery, useFantasyActionMutation,
    useCreateFantasyTournamentMutation, useJoinFantasyTournamentMutation,
} = api;
