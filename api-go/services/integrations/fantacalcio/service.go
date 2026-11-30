package fantacalcio

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Tournament struct {
	ID        uint   `json:"id" gorm:"primaryKey"`
	OwnerID   uint   `json:"-"`
	Code      string `json:"-" gorm:"uniqueIndex;not null"`
	Name      string `json:"name"`
	Season    int    `json:"season"`
	Pending   bool   `json:"-" gorm:"index"`
	AutoScore bool   `json:"autoScore" gorm:"not null;default:false"`
	Game      Game   `json:"game" gorm:"type:jsonb;serializer:json;not null"`
}

func (Tournament) TableName() string { return "fantacalcio_tournaments" }

type Member struct {
	UserID       uint `gorm:"primaryKey;autoIncrement:false"`
	TournamentID uint `gorm:"primaryKey;autoIncrement:false;index"`
	Team         int
}

func (Member) TableName() string { return "fantacalcio_members" }

type summary struct {
	ID     uint   `json:"id"`
	Name   string `json:"name"`
	Season int    `json:"season"`
}

type view struct {
	Tournament
	Organizer     bool      `json:"organizer"`
	Invite        string    `json:"invite,omitempty"`
	MyTeam        int       `json:"myTeam"`
	FeedAvailable bool      `json:"feedAvailable"`
	ServerTime    time.Time `json:"serverTime"`
}

type createInput struct {
	Name     string `json:"name"`
	TeamName string `json:"teamName"`
	Season   int    `json:"season"`
	Budget   int    `json:"budget"`
}

type action struct {
	Kind     string    `json:"kind"`
	Name     string    `json:"name"`
	Players  []Player  `json:"players"`
	Player   int       `json:"player"`
	Team     int       `json:"team"`
	Bid      int       `json:"bid"`
	Round    int       `json:"round"`
	Deadline time.Time `json:"deadline"`
	Enabled  bool      `json:"enabled"`
	Lineup
	Ratings []Rating `json:"ratings"`
}

type Service struct {
	db   *gorm.DB
	feed *footballFeed
}

func NewService(db *gorm.DB, key string) *Service {
	s := &Service{db: db}
	if key = strings.TrimSpace(key); key != "" {
		s.feed = newFootballFeed(key)
	}
	return s
}

func (s *Service) list(ctx context.Context, userID uint) ([]summary, error) {
	list := []summary{}
	err := s.db.WithContext(ctx).Table("fantacalcio_tournaments AS t").Select("t.id, t.name, t.season").
		Joins("JOIN fantacalcio_members AS m ON m.tournament_id = t.id").
		Where("m.user_id = ?", userID).Order("t.id DESC").Scan(&list).Error
	return list, err
}

func (s *Service) create(ctx context.Context, userID uint, in createInput) (uint, error) {
	in.Name, in.TeamName = strings.TrimSpace(in.Name), strings.TrimSpace(in.TeamName)
	if in.Name == "" || len(in.Name) > 80 || in.TeamName == "" || len(in.TeamName) > 80 ||
		in.Season < 2010 || in.Season > time.Now().Year()+1 || in.Budget < 11 || in.Budget > 10000 {
		return 0, invalid("Enter tournament and team names, a valid season start year, and a budget of 11-10,000 credits")
	}
	code, err := uuid.NewRandom()
	if err != nil {
		return 0, err
	}
	t := Tournament{OwnerID: userID, Code: code.String(), Name: in.Name, Season: in.Season, Game: Game{
		Players: map[int]Player{},
		Teams:   []Team{{ID: 1, Name: in.TeamName, Credits: in.Budget, Roster: []int{}}},
		Rounds:  []Round{},
	}}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&t).Error; err != nil {
			return err
		}
		return tx.Create(&Member{UserID: userID, TournamentID: t.ID, Team: 1}).Error
	})
	return t.ID, err
}

func (s *Service) join(ctx context.Context, userID uint, code, name string) (uint, error) {
	invite, err := uuid.Parse(strings.TrimSpace(code))
	if err != nil {
		return 0, invalid("Enter a valid tournament invite code")
	}
	var t Tournament
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, "code = ?", invite.String()).Error; err != nil {
			return err
		}
		_, err := loadMember(tx, t.ID, userID)
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := t.Game.addTeam(name, false); err != nil {
			return err
		}
		if err := tx.Create(&Member{UserID: userID, TournamentID: t.ID, Team: len(t.Game.Teams)}).Error; err != nil {
			return err
		}
		return tx.Save(&t).Error
	})
	return t.ID, err
}

func loadMember(db *gorm.DB, id, userID uint) (Member, error) {
	var m Member
	err := db.First(&m, "tournament_id = ? AND user_id = ?", id, userID).Error
	return m, err
}

func (s *Service) get(ctx context.Context, userID, id uint) (view, error) {
	db := s.db.WithContext(ctx)
	m, err := loadMember(db, id, userID)
	if err != nil {
		return view{}, err
	}
	var t Tournament
	if err := db.First(&t, id).Error; err != nil {
		return view{}, err
	}
	now := time.Now().UTC()
	v := view{Tournament: t, Organizer: userID == t.OwnerID, MyTeam: m.Team, FeedAvailable: s.feed != nil, ServerTime: now}
	if v.Organizer && !t.Game.Started {
		v.Invite = t.Code
	}
	for _, r := range v.Game.Rounds {
		if now.Before(r.Deadline) {
			for team := range r.Lineups {
				if team != m.Team && !(v.Organizer && t.Game.Teams[team-1].Bot) {
					delete(r.Lineups, team)
				}
			}
		}
	}
	return v, nil
}

func (s *Service) update(ctx context.Context, userID, id uint, a action) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		m, err := loadMember(tx, id, userID)
		if err != nil {
			return err
		}
		var t Tournament
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, id).Error; err != nil {
			return err
		}
		if a.Kind == "auto-score" && a.Enabled && s.feed == nil && userID == t.OwnerID {
			return invalid("Configure the API-Football key on the server first")
		}
		if err := t.apply(m, a, time.Now()); err != nil {
			return err
		}
		return tx.Save(&t).Error
	})
}

var errOrganizer = errors.New("Only the organizer can perform this action")

func (t *Tournament) apply(m Member, a action, now time.Time) error {
	g := &t.Game
	organizer := m.UserID == t.OwnerID
	if a.Kind != "bid" && a.Kind != "lineup" && !organizer {
		return errOrganizer
	}
	team := m.Team
	if a.Kind == "bid" || a.Kind == "lineup" {
		if a.Team != 0 && a.Team != m.Team {
			if !organizer || a.Team < 1 || a.Team > len(g.Teams) || !g.Teams[a.Team-1].Bot {
				return errOrganizer
			}
			team = a.Team
		}
	}
	switch a.Kind {
	case "auto-score":
		t.AutoScore = a.Enabled
		return nil
	case "players":
		return g.addPlayers(a.Players)
	case "bot":
		return g.addTeam(a.Name, true)
	case "nominate":
		return g.nominate(a.Player)
	case "bid":
		return g.bid(team, a.Player, a.Bid)
	case "close":
		return g.closeLot(a.Player, a.Bid)
	case "round":
		if err := g.openRound(a.Round, a.Deadline, now); err != nil {
			return err
		}
		t.Pending = true
		return nil
	case "lineup", "ratings":
		r := g.round(a.Round)
		if r == nil {
			return invalid("Open this round first")
		}
		if a.Kind == "lineup" {
			return g.setLineup(r, team, a.Lineup, now)
		}
		if a.Ratings == nil {
			return invalid("Provide a complete array of rated players")
		}
		if err := g.settle(r, a.Ratings, "manual", now); err != nil {
			return err
		}
		t.updatePending()
		return nil
	default:
		return invalid("Unknown tournament action")
	}
}

func (t *Tournament) updatePending() {
	t.Pending = false
	for _, r := range t.Game.Rounds {
		if r.Source == "" {
			t.Pending = true
			break
		}
	}
}
