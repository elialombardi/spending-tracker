package fantacalcio

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

type Player struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type Team struct {
	ID      int    `json:"id"`
	Bot     bool   `json:"bot"`
	Name    string `json:"name"`
	Credits int    `json:"credits"`
	Roster  []int  `json:"roster"`
}

type Auction struct {
	Player int `json:"player"`
	Team   int `json:"team"`
	Bid    int `json:"bid"`
}

type Lineup struct {
	Starters []int `json:"starters"`
	Bench    []int `json:"bench"`
}

type Rating struct {
	ID       int     `json:"id"`
	Rating   float64 `json:"rating"`
	Goals    int     `json:"goals,omitempty"`
	Assists  int     `json:"assists,omitempty"`
	Yellow   int     `json:"yellow,omitempty"`
	Red      int     `json:"red,omitempty"`
	OwnGoals int     `json:"ownGoals,omitempty"`
	Missed   int     `json:"missed,omitempty"`
	Saved    int     `json:"saved,omitempty"`
	Conceded int     `json:"conceded,omitempty"`
}

type Score struct {
	Team   int     `json:"team"`
	Points float64 `json:"points"`
	Goals  int     `json:"goals"`
}

type Match struct {
	Home Score  `json:"home"`
	Away *Score `json:"away,omitempty"`
}

type Round struct {
	Number   int            `json:"number"`
	Deadline time.Time      `json:"deadline"`
	Lineups  map[int]Lineup `json:"lineups"`
	Results  []Match        `json:"results,omitempty"`
	Source   string         `json:"source,omitempty"`
}

type Game struct {
	Players map[int]Player `json:"players"`
	Teams   []Team         `json:"teams"`
	Auction *Auction       `json:"auction"`
	Started bool           `json:"started"`
	Rounds  []Round        `json:"rounds"`
}

var roleLimits = map[string]int{"G": 3, "D": 8, "M": 8, "F": 6}

func validFormation(roles map[string]int) bool {
	return roles["G"] == 1 && roles["D"] >= 3 && roles["D"] <= 5 &&
		roles["M"] >= 2 && roles["M"] <= 5 && roles["F"] >= 1 && roles["F"] <= 3
}

func (g *Game) addPlayers(players []Player) error {
	if len(players) == 0 || len(g.Players)+len(players) > 1500 {
		return invalid("Provide players without exceeding the 1,500-player catalog limit")
	}
	for _, p := range players {
		p.Name = strings.TrimSpace(p.Name)
		if p.ID < 1 || p.Name == "" || len(p.Name) > 100 || roleLimits[p.Role] == 0 {
			return invalid("Each player needs a positive ID, a name of up to 100 bytes, and role G, D, M or F")
		}
		if _, exists := g.Players[p.ID]; exists {
			return invalid("Player ID %d is already in the catalog", p.ID)
		}
		g.Players[p.ID] = p
	}
	return nil
}

func (g *Game) addTeam(name string, bot bool) error {
	name = strings.TrimSpace(name)
	if g.Started || g.Auction != nil || len(g.Teams) >= 16 || len(g.Rounds) > 0 {
		return invalid("Teams can only join before the auction starts, up to 16 teams")
	}
	if name == "" || len(name) > 80 {
		return invalid("Enter a team name of up to 80 bytes")
	}
	for _, t := range g.Teams {
		if strings.EqualFold(t.Name, name) {
			return invalid("That team name is already in use")
		}
	}
	g.Teams = append(g.Teams, Team{ID: len(g.Teams) + 1, Bot: bot, Name: name, Credits: g.Teams[0].Credits, Roster: []int{}})
	return nil
}

func (g *Game) nominate(id int) error {
	if len(g.Rounds) > 0 {
		return invalid("The auction is over once the first round opens")
	}
	if g.Auction != nil {
		return invalid("Close the current lot before nominating another player")
	}
	if _, ok := g.Players[id]; !ok {
		return invalid("Select a player from the catalog")
	}
	for _, t := range g.Teams {
		if slices.Contains(t.Roster, id) {
			return invalid("This player already belongs to a team")
		}
	}
	g.Started = true
	g.Auction = &Auction{Player: id}
	return nil
}

func (g *Game) openRound(number int, deadline, now time.Time) error {
	if number < 1 || number > 38 || !deadline.After(now) || g.round(number) != nil {
		return invalid("Choose an unused Serie A round (1-38) and a future lineup deadline")
	}
	if g.Auction != nil {
		return invalid("Close the current lot before opening a round")
	}
	if len(g.Rounds) == 0 {
		for _, t := range g.Teams {
			roles := map[string]int{}
			for _, id := range t.Roster {
				roles[g.Players[id].Role]++
			}
			usable := min(roles["G"], 1) + min(roles["D"], 5) + min(roles["M"], 5) + min(roles["F"], 3)
			if usable < 11 || roles["G"] < 1 || roles["D"] < 3 || roles["M"] < 2 || roles["F"] < 1 {
				return invalid("%s needs a roster that can field a valid starting XI", t.Name)
			}
		}
	}
	g.Rounds = append(g.Rounds, Round{Number: number, Deadline: deadline.UTC(), Lineups: map[int]Lineup{}})
	slices.SortFunc(g.Rounds, func(a, b Round) int { return a.Number - b.Number })
	return nil
}

func (g *Game) round(number int) *Round {
	for i := range g.Rounds {
		if g.Rounds[i].Number == number {
			return &g.Rounds[i]
		}
	}
	return nil
}

func (g *Game) bid(team, player, bid int) error {
	a := g.Auction
	if a == nil || a.Player != player || bid <= a.Bid {
		return invalid("Bid above the current price on the current lot")
	}
	t := &g.Teams[team-1]
	role := g.Players[a.Player].Role
	roles := map[string]int{}
	for _, id := range t.Roster {
		roles[g.Players[id].Role]++
	}
	roles[role]++
	if roles[role] > roleLimits[role] || bid > t.Credits {
		return invalid("The bid exceeds the team's remaining credits or positional roster limit")
	}
	needed := 0
	for r, minSlots := range map[string]int{"G": 1, "D": 3, "M": 2, "F": 1} {
		needed += max(0, minSlots-roles[r])
	}
	// Only players who can start together count toward the minimum XI.
	usable := min(roles["G"], 1) + min(roles["D"], 5) + min(roles["M"], 5) + min(roles["F"], 3)
	if t.Credits-bid < max(needed, 11-usable) {
		return invalid("Leave at least one credit for each player still needed to field a valid XI")
	}
	a.Team, a.Bid = team, bid
	return nil
}

func (g *Game) closeLot(player, bid int) error {
	a := g.Auction
	if a == nil || a.Player != player || a.Bid != bid {
		return invalid("The auction changed; review the current lot before closing it")
	}
	if a.Team != 0 {
		t := &g.Teams[a.Team-1]
		t.Roster = append(t.Roster, a.Player)
		t.Credits -= a.Bid
	}
	g.Auction = nil
	return nil
}

func (g *Game) setLineup(r *Round, team int, lineup Lineup, now time.Time) error {
	if !now.Before(r.Deadline) {
		return invalid("Lineups are locked for this round")
	}
	if len(lineup.Starters) != 11 || len(lineup.Bench) > 7 {
		return invalid("Select 11 starters and at most 7 substitutes")
	}
	seen := map[int]bool{}
	roles := map[string]int{}
	for i, id := range slices.Concat(lineup.Starters, lineup.Bench) {
		if seen[id] || !slices.Contains(g.Teams[team-1].Roster, id) {
			return invalid("Lineups must use distinct players from the team's own roster")
		}
		seen[id] = true
		if i < 11 {
			roles[g.Players[id].Role]++
		}
	}
	if !validFormation(roles) {
		return invalid("Use 1 goalkeeper, 3-5 defenders, 2-5 midfielders and 1-3 forwards")
	}
	if lineup.Bench == nil {
		lineup.Bench = []int{}
	}
	r.Lineups[team] = lineup
	return nil
}

func (g *Game) settle(r *Round, ratings []Rating, source string, now time.Time) error {
	if now.Before(r.Deadline) {
		return invalid("Scores can only be published after the lineup deadline")
	}
	points := make(map[int]float64, len(ratings))
	for _, p := range ratings {
		if p.ID < 1 || !(p.Rating > 0 && p.Rating <= 10) {
			return invalid("Each rating needs a positive player ID and a rating greater than 0 and at most 10")
		}
		if source == "manual" {
			if _, ok := g.Players[p.ID]; !ok {
				return invalid("Unknown player ID %d in ratings", p.ID)
			}
		}
		for _, stat := range []int{p.Goals, p.Assists, p.Yellow, p.Red, p.OwnGoals, p.Missed, p.Saved, p.Conceded} {
			if stat < 0 || stat > 30 {
				return invalid("Invalid event count for player %d", p.ID)
			}
		}
		if _, exists := points[p.ID]; exists {
			return invalid("Duplicate rating for player %d", p.ID)
		}
		points[p.ID] = p.Rating + float64(3*p.Goals+p.Assists-p.Red-2*p.OwnGoals-3*p.Missed) - 0.5*float64(p.Yellow)
		if g.Players[p.ID].Role == "G" {
			points[p.ID] += float64(3*p.Saved - p.Conceded)
		}
	}
	score := func(team int) Score {
		lineup := r.Lineups[team]
		total := 0.0
		used := map[int]bool{}
		subs := 0
		for _, id := range lineup.Starters {
			if value, ok := points[id]; ok {
				total += value
				continue
			}
			if subs == 3 {
				continue
			}
			for _, reserve := range lineup.Bench {
				if value, ok := points[reserve]; ok && !used[reserve] && g.Players[id].Role == g.Players[reserve].Role {
					total += value
					used[reserve] = true
					subs++
					break
				}
			}
		}
		total = math.Round(total*100) / 100
		goals := 0
		if total >= 66 {
			goals = 1 + int((total-66)/6)
		}
		return Score{Team: team, Points: total, Goals: goals}
	}
	r.Results = nil
	for _, pair := range pairings(len(g.Teams), r.Number) {
		m := Match{Home: score(pair[0])}
		if pair[1] != 0 {
			away := score(pair[1])
			m.Away = &away
		}
		r.Results = append(r.Results, m)
	}
	r.Source = source
	return nil
}

func pairings(teams, round int) [][2]int {
	n := teams + teams%2
	order := make([]int, n)
	order[0] = 1
	for i := 1; i < n; i++ {
		team := 2 + (i-1+round-1)%(n-1)
		if team <= teams {
			order[i] = team
		}
	}
	pairs := make([][2]int, 0, n/2)
	for i := range n / 2 {
		a, b := order[i], order[n-1-i]
		if a == 0 {
			a, b = b, a
		}
		pairs = append(pairs, [2]int{a, b})
	}
	return pairs
}

type ruleError string

func (e ruleError) Error() string { return string(e) }

func invalid(format string, args ...any) error {
	return ruleError(fmt.Sprintf(format, args...))
}
