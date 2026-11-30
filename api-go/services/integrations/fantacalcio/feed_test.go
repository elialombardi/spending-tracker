package fantacalcio

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDailySyncWaitsForFinalFixturesAndPreservesManualScore(t *testing.T) {
	s := testService(t)
	ctx := t.Context()
	id, err := s.create(ctx, 10, createInput{"League", "Owner", 2024, 100})
	must(t, err)
	var tournament Tournament
	must(t, s.db.First(&tournament, id).Error)
	now := time.Now().UTC()
	tournament.AutoScore = true
	tournament.Game.Players[11] = Player{ID: 11, Role: "F", Name: "Forward"}
	tournament.Game.Rounds = []Round{{
		Number: 1, Deadline: now.Add(-time.Hour), Lineups: map[int]Lineup{1: {Starters: []int{11}}},
	}}
	tournament.updatePending()
	must(t, s.db.Save(&tournament).Error)

	status := make(chan string, 3)
	var detailCalls = make(chan struct{}, 3)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-apisports-key") != "test-key" {
			t.Error("API-Football key missing")
		}
		var rows []map[string]any
		query := r.URL.Query()
		if query.Get("ids") == "" {
			if query.Get("league") != "135" || query.Get("season") != "2024" || query.Get("round") != "Regular Season - 1" {
				t.Errorf("unexpected fixture query: %v", query)
			}
			select {
			case last := <-status:
				for id := 1; id <= 10; id++ {
					short := "FT"
					if id == 10 {
						short = last
					}
					rows = append(rows, map[string]any{"fixture": map[string]any{"id": id, "status": map[string]string{"short": short}}})
				}
			default:
				t.Error("already settled round was requested again")
			}
		} else {
			detailCalls <- struct{}{}
			if query.Get("ids") != "1-2-3-4-5-6-7-8-9-10" {
				t.Errorf("unexpected request for fixture details: %v", query)
			}
			for id := 1; id <= 10; id++ {
				sides := []map[string]any{}
				for side := 1; side <= 2; side++ {
					players := []map[string]any{}
					for i := 1; i <= 7; i++ {
						pid := (id-1)*100 + side*10 + i
						players = append(players, map[string]any{
							"player": map[string]int{"id": pid},
							"statistics": []map[string]any{{
								"games": map[string]string{"rating": "6.5"},
								"goals": map[string]int{"total": 1},
							}},
						})
					}
					sides = append(sides, map[string]any{"team": map[string]int{"id": side}, "players": players})
				}
				rows = append(rows, map[string]any{
					"fixture": map[string]int{"id": id}, "players": sides,
					"events": []map[string]any{{"player": map[string]int{"id": 11}, "type": "Goal", "detail": "Own Goal"}},
				})
			}
		}
		if err := json.NewEncoder(w).Encode(map[string]any{"errors": []any{}, "response": rows}); err != nil {
			t.Error(fmt.Errorf("write test response: %w", err))
		}
	}))
	defer server.Close()
	s.feed = newFootballFeed("test-key")
	s.feed.origin = server.URL

	status <- "PST"
	must(t, s.sync(ctx, now))
	view, err := s.get(ctx, 10, id)
	must(t, err)
	if !view.Pending || len(view.Game.Rounds[0].Results) != 0 || len(detailCalls) != 0 {
		t.Fatal("postponed fixture should prevent settlement")
	}
	status <- "FT"
	must(t, s.sync(ctx, now))
	view, err = s.get(ctx, 10, id)
	must(t, err)
	r := view.Game.Rounds[0]
	if view.Pending || r.Source != "api-football" || len(r.Results) != 1 || r.Results[0].Home.Points != 7.5 {
		t.Fatalf("unexpected settled round: %+v", r)
	}
	must(t, s.update(ctx, 10, id, action{Kind: "ratings", Round: 1, Ratings: []Rating{{ID: 11, Rating: 8}}}))
	must(t, s.sync(ctx, now))
	view, err = s.get(ctx, 10, id)
	must(t, err)
	r = view.Game.Rounds[0]
	if r.Source != "manual" || r.Results[0].Home.Points != 8 || len(detailCalls) != 1 {
		t.Fatalf("manual correction was not preserved: %+v", r)
	}
}
