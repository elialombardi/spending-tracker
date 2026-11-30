package fantacalcio

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	_ "modernc.org/sqlite"
)

func testService(t *testing.T) *Service {
	t.Helper()
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetMaxOpenConns(1)
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: conn}), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&Tournament{}, &Member{}); err != nil {
		t.Fatal(err)
	}
	return NewService(db, "")
}

func TestTournamentMembershipAndAuction(t *testing.T) {
	s := testService(t)
	ctx := t.Context()
	id, err := s.create(ctx, 10, createInput{"League", "Owner", 2024, 100})
	must(t, err)
	other, err := s.create(ctx, 20, createInput{"Other", "Home", 2024, 100})
	must(t, err)
	owner, err := s.get(ctx, 10, id)
	must(t, err)
	if _, err := s.get(ctx, 20, id); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("nonmember read: %v", err)
	}
	joined, err := s.join(ctx, 20, owner.Invite, "Guest")
	must(t, err)
	list, err := s.list(ctx, 20)
	must(t, err)
	if joined != id || len(list) != 2 || list[0].ID != other || list[1].ID != id {
		t.Fatalf("wrong membership: %d, %+v", joined, list)
	}
	guest, err := s.get(ctx, 20, id)
	must(t, err)
	if guest.Organizer || guest.Invite != "" || guest.MyTeam != 2 {
		t.Fatalf("unexpected guest access: %+v", guest)
	}
	update := func(uid uint, a action) error { return s.update(ctx, uid, id, a) }
	must(t, update(10, action{Kind: "bot", Name: "Bot"}))
	must(t, update(10, action{Kind: "players", Players: []Player{{101, "Keeper", "G"}}}))
	if err := update(20, action{Kind: "nominate", Player: 101}); !errors.Is(err, errOrganizer) {
		t.Fatalf("guest managed auction: %v", err)
	}
	must(t, update(10, action{Kind: "nominate", Player: 101}))
	if _, err := s.join(ctx, 30, owner.Invite, "Late"); err == nil {
		t.Fatal("late account joined")
	}
	if err := update(10, action{Kind: "bid", Player: 101, Team: 2, Bid: 20}); !errors.Is(err, errOrganizer) {
		t.Fatalf("organizer placed a bid for a human: %v", err)
	}
	if err := update(20, action{Kind: "bid", Player: 101, Bid: 91}); err == nil {
		t.Fatal("bid spent credits reserved for the remaining ten starters")
	}
	must(t, update(20, action{Kind: "bid", Player: 101, Bid: 89}))
	must(t, update(10, action{Kind: "bid", Player: 101, Team: 3, Bid: 90}))
	if err := update(10, action{Kind: "close", Player: 101, Bid: 89}); err == nil {
		t.Fatal("stale auction close succeeded")
	}
	must(t, update(10, action{Kind: "close", Player: 101, Bid: 90}))
	state, err := s.get(ctx, 20, id)
	must(t, err)
	bot := state.Game.Teams[2]
	if bot.Credits != 10 || !slices.Equal(bot.Roster, []int{101}) || state.Game.Auction != nil {
		t.Fatalf("award not persisted: %+v", state.Game)
	}
	if err := update(10, action{Kind: "nominate", Player: 101}); err == nil {
		t.Fatal("a sold player was nominated again")
	}
}

func TestLineupAndClassicScoring(t *testing.T) {
	g := Game{Players: map[int]Player{}, Teams: []Team{{ID: 1}}}
	for i, role := range []string{"G", "D", "D", "D", "D", "M", "M", "M", "M", "F", "F", "M", "F"} {
		id := i + 1
		g.Players[id] = Player{ID: id, Role: role}
		g.Teams[0].Roster = append(g.Teams[0].Roster, id)
	}
	now := time.Now()
	must(t, g.openRound(1, now.Add(time.Hour), now))
	r := g.round(1)
	team := Lineup{Starters: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, Bench: []int{12, 13}}
	must(t, g.setLineup(r, 1, team, now))
	if err := g.setLineup(r, 1, team, r.Deadline); err == nil {
		t.Fatal("accepted a lineup at kickoff")
	}
	ratings := []Rating{{ID: 1, Rating: 6, Saved: 1, Conceded: 2}, {ID: 2, Rating: 6, Yellow: 1}}
	for _, id := range []int{3, 4, 5, 7, 8, 9, 10} {
		ratings = append(ratings, Rating{ID: id, Rating: 6})
	}
	ratings = append(ratings, Rating{ID: 12, Rating: 6, Goals: 1}, Rating{ID: 13, Rating: 6, Assists: 1})
	must(t, g.settle(r, ratings, "manual", r.Deadline))
	want := Score{Team: 1, Points: 70.5, Goals: 1}
	if r.Results[0].Home != want || r.Results[0].Away != nil {
		t.Fatalf("solo result = %+v, want %+v and no opponent", r.Results[0], want)
	}
	ratings[len(ratings)-1].Rating = 7.5
	must(t, g.settle(r, ratings, "manual", r.Deadline))
	if got := r.Results[0].Home; got.Points != 72 || got.Goals != 2 {
		t.Fatalf("exact goal threshold after correction: %+v", got)
	}
}

func TestRoundRobinPairsEveryOpponentExactlyOnce(t *testing.T) {
	seen := map[[2]int]bool{}
	byes := map[int]int{}
	for round := 1; round <= 5; round++ {
		for _, pair := range pairings(5, round) {
			if pair[1] == 0 {
				byes[pair[0]]++
				continue
			}
			slices.Sort(pair[:])
			if seen[pair] {
				t.Fatalf("repeat matchup: %v", pair)
			}
			seen[pair] = true
		}
	}
	if len(seen) != 10 || len(byes) != 5 {
		t.Fatalf("missing matchups or byes: %v, %v", seen, byes)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
