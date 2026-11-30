import { Button, Paper, Stack, Typography } from '@mui/material';
import { Link } from 'react-router-dom';
import { lineupRules } from './game';

const rules = [
    ['What is Fantacalcio?', 'You build a fantasy team from real Serie A players. Their ratings and real match events earn fantasy points. In a league, those points turn into fantasy goals for head-to-head matches. These are the Classic rules used by this app; other leagues may use different rules.'],
    ['Create or join a tournament', 'Choose the Serie A season start year and a budget of 11–10,000 credits per team. You can play solo or have up to 16 teams. Each human joins with their own app account and an invite code. The organizer adds AI teams and imports the player catalog. Joining closes when the first lot opens.'],
    ['Buy players at auction', 'The organizer opens and closes one lot at a time. The opening bid is at least one credit. Each new bid must beat the current highest bid. The winner pays only when the organizer awards the player. A player can belong to only one team. Rosters cap at 3 goalkeepers (G), 8 defenders (D), 8 midfielders (M) and 6 forwards (F). A bid must leave at least one credit for each player still needed to field a legal starting XI. Players with no bids remain available. Once the first round opens, the auction ends and rosters are fixed.'],
    ['Set your lineup', `${lineupRules} Use only players you own, with no duplicates. The organizer sets each deadline at the first real kickoff of the round. You can replace your lineup until that deadline; there is no automatic carryover. Other teams’ lineups are hidden until the deadline.`],
    ['Substitutes and unrated players', 'Unrated starters are replaced by the first rated, unused bench player in the same position, following starter order. Up to three substitutions are allowed. An unreplaced starter earns zero. A team that does not submit a lineup earns zero fantasy points and zero goals.'],
    ['Calculate fantasy points', 'Start with each player’s rating. Add 3 per goal and 1 per assist. Deduct 0.5 per yellow card, 1 per red card, 2 per own goal and 3 per missed penalty. For goalkeepers only, add 3 per penalty saved and deduct 1 per goal conceded. The team total is rounded to two decimals. There are no captain, clean-sheet, home, defense, or formation bonuses.'],
    ['Turn points into goals', 'Below 66 points: 0 goals. 66–71.99: 1 goal; 72–77.99: 2; 78–83.99: 3. Add another goal for every additional 6 points.'],
    ['Fixtures and standings', 'Pairings rotate by Serie A round number. A win is worth 3 league points, a draw 1 and a loss 0. With an odd number of teams, one team has a bye and earns only fantasy points that round. Solo play always counts fantasy points only. Standings sort by league points, goal difference, total fantasy points, then team registration order.'],
    ['Play with AI', 'Choose your team or, if you organize the tournament, an AI team. Copy the bid or lineup prompt into an AI website of your choice. Review the reply, then paste it back and apply it. The same budget, roster and deadline rules apply. AI does not act in the background, and no prompt is automatically sent to a provider.'],
    ['Publish round results', 'When configured, the server checks the feed on startup and every 24 hours. An opened round is scored only after its deadline and once all 10 Serie A matches have finished and ratings are available. Postponements delay settlement. The organizer can instead import a complete set of ratings, or replace a published result to correct it. An omitted player is treated as unrated.'],
    ['Import formats for organizers', 'The player catalog is a JSON array, for example [{"id":101,"name":"Example keeper","role":"G"}]. Use API-Football player IDs if you want automatic scoring. Manual ratings are another JSON array, for example [{"id":101,"rating":6.5,"saved":1,"conceded":2}]. Each rated player needs an id and rating (greater than 0 and at most 10). Optional event fields are goals, assists, yellow, red, ownGoals, missed, saved, and conceded; omitted fields count as zero. Each import replaces the round’s previous result, so include all applicable rated players.'],
];

export default function RulesPage() {
    return (
        <Stack spacing={2} sx={{ maxWidth: 960, mx: 'auto' }}>
            <Button component={Link} to="/fantacalcio" sx={{ alignSelf: 'start' }}>Your tournaments</Button>
            <Typography component="h1" variant="h4">Fantacalcio rules</Typography>
            {rules.map(([title, detail]) => (
                <Paper key={title} sx={{ p: 2 }}>
                    <Typography component="h2" variant="h6">{title}</Typography>
                    <Typography sx={{ mt: 0.5 }}>{detail}</Typography>
                </Paper>
            ))}
        </Stack>
    );
}
