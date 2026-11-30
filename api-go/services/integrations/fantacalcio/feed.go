package fantacalcio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/integrations/jobs"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type footballFeed struct {
	client *http.Client
	origin string
	key    string
}

func newFootballFeed(key string) *footballFeed {
	return &footballFeed{
		client: &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		origin: "https://v3.football.api-sports.io",
		key:    key,
	}
}

type fixture struct {
	Fixture struct {
		ID     int
		Status struct{ Short string }
	}
	Events []struct {
		Player struct{ ID int }
		Type   string
		Detail string
	}
	Players []struct {
		Team    struct{ ID int }
		Players []struct {
			Player     struct{ ID int }
			Statistics []struct {
				Games   struct{ Rating string }
				Goals   struct{ Total, Assists, Conceded int }
				Cards   struct{ Yellow, Red int }
				Penalty struct{ Missed, Saved int }
			}
		}
	}
}

func (f *footballFeed) fixtures(ctx context.Context, query url.Values) ([]fixture, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.origin+"/fixtures?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-apisports-key", f.key)
	res, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API-Football returned HTTP %d", res.StatusCode)
	}
	var body struct {
		Errors   json.RawMessage
		Response []fixture
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode API-Football fixtures: %w", err)
	}
	switch strings.Join(strings.Fields(string(body.Errors)), "") {
	case "[]", "{}", "null":
		return body.Response, nil
	default:
		return nil, errors.New("API-Football reported an error; check key, season coverage and request quota")
	}
}

var errRoundIncomplete = errors.New("Serie A round is incomplete")

func (f *footballFeed) ratings(ctx context.Context, season, round int) ([]Rating, error) {
	fixtures, err := f.fixtures(ctx, url.Values{
		"league": {"135"}, "season": {strconv.Itoa(season)}, "round": {fmt.Sprintf("Regular Season - %d", round)},
	})
	if err != nil {
		return nil, err
	}
	if len(fixtures) == 0 {
		return nil, errors.New("API-Football returned no fixtures; check season coverage")
	}
	if len(fixtures) != 10 {
		return nil, fmt.Errorf("expected 10 Serie A fixtures, got %d", len(fixtures))
	}
	ids := make([]string, 0, len(fixtures))
	expected := map[int]bool{}
	for _, row := range fixtures {
		switch row.Fixture.Status.Short {
		case "FT", "AET", "PEN":
		default:
			return nil, errRoundIncomplete
		}
		if row.Fixture.ID <= 0 || expected[row.Fixture.ID] {
			return nil, errors.New("invalid or duplicate API-Football fixture ID")
		}
		expected[row.Fixture.ID] = true
		ids = append(ids, strconv.Itoa(row.Fixture.ID))
	}
	details, err := f.fixtures(ctx, url.Values{"ids": {strings.Join(ids, "-")}})
	if err != nil {
		return nil, err
	}
	var ratings []Rating
	seen := map[int]bool{}
	for _, row := range details {
		if !expected[row.Fixture.ID] || len(row.Players) != 2 || row.Players[0].Team.ID <= 0 ||
			row.Players[1].Team.ID <= 0 || row.Players[0].Team.ID == row.Players[1].Team.ID || row.Events == nil {
			return nil, fmt.Errorf("incomplete player statistics or events for fixture %d", row.Fixture.ID)
		}
		delete(expected, row.Fixture.ID)
		ownGoals := map[int]int{}
		for _, event := range row.Events {
			if event.Type == "Goal" && event.Detail == "Own Goal" {
				ownGoals[event.Player.ID]++
			}
		}
		for _, side := range row.Players {
			rated := 0
			for _, p := range side.Players {
				if len(p.Statistics) != 1 || p.Statistics[0].Games.Rating == "" {
					continue
				}
				st := p.Statistics[0]
				value, err := strconv.ParseFloat(st.Games.Rating, 64)
				if err != nil || !(value > 0 && value <= 10) || p.Player.ID <= 0 || seen[p.Player.ID] {
					return nil, fmt.Errorf("invalid or duplicate rating for API-Football player %d", p.Player.ID)
				}
				seen[p.Player.ID] = true
				rated++
				ratings = append(ratings, Rating{
					ID: p.Player.ID, Rating: value, Goals: st.Goals.Total, Assists: st.Goals.Assists,
					Yellow: st.Cards.Yellow, Red: st.Cards.Red, OwnGoals: ownGoals[p.Player.ID],
					Missed: st.Penalty.Missed, Saved: st.Penalty.Saved, Conceded: st.Goals.Conceded,
				})
			}
			if rated < 7 {
				return nil, fmt.Errorf("missing ratings for fixture %d team %d", row.Fixture.ID, side.Team.ID)
			}
		}
	}
	if len(expected) != 0 {
		return nil, errors.New("API-Football did not return all fixture details")
	}
	return ratings, nil
}

func (s *Service) StartBackgroundSync(ctx context.Context) <-chan struct{} {
	if s.feed == nil {
		done := make(chan struct{})
		close(done)
		return done
	}
	return jobs.Start(ctx, 24*time.Hour, func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
		defer cancel()
		if err := s.sync(ctx, time.Now()); err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("Fantacalcio sync: %v", err)
		}
	})
}

func (s *Service) sync(ctx context.Context, now time.Time) error {
	var tournaments []Tournament
	if err := s.db.WithContext(ctx).Where("pending = ? AND auto_score = ?", true, true).Find(&tournaments).Error; err != nil {
		return err
	}
	type result struct {
		ratings []Rating
		err     error
	}
	cache := map[[2]int]result{}
	for _, t := range tournaments {
		for _, r := range t.Game.Rounds {
			if err := ctx.Err(); err != nil {
				return err
			}
			if r.Source != "" || now.Before(r.Deadline) {
				continue
			}
			key := [2]int{t.Season, r.Number}
			data, ok := cache[key]
			if !ok {
				data.ratings, data.err = s.feed.ratings(ctx, t.Season, r.Number)
				cache[key] = data
				if data.err != nil && !errors.Is(data.err, errRoundIncomplete) {
					log.Printf("Fantacalcio season %d round %d: %v", t.Season, r.Number, data.err)
				}
			}
			if data.err != nil {
				continue
			}
			err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				var latest Tournament
				if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&latest, t.ID).Error; err != nil {
					return err
				}
				current := latest.Game.round(r.Number)
				if current == nil || current.Source != "" || !latest.AutoScore {
					return nil
				}
				matchesCatalog := false
				for _, rating := range data.ratings {
					if _, ok := latest.Game.Players[rating.ID]; ok {
						matchesCatalog = true
						break
					}
				}
				if !matchesCatalog {
					return errors.New("no API-Football ratings match the tournament player IDs")
				}
				if err := latest.Game.settle(current, data.ratings, "api-football", now); err != nil {
					return err
				}
				latest.updatePending()
				return tx.Save(&latest).Error
			})
			if err != nil {
				log.Printf("Fantacalcio tournament %d round %d: %v", t.ID, r.Number, err)
			}
		}
	}
	return nil
}
