package workouts

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type WorkoutService interface {
	// Session Operations
	CreateSession(req *CreateSessionRequest) (*SessionResponse, error)
	GetSessionByID(id uint) (*SessionResponse, error)
	ListSessions(query *PaginationQuery) (*PaginatedResponse[SessionResponse], error)
	ReorderSessions(ids []uint) error
	UpdateSession(id uint, req *UpdateSessionRequest) (*SessionResponse, error)
	DeleteSession(id uint) error

	// Workout Operations
	ImportWorkout(req *ImportWorkoutRequest) (*WorkoutResponse, error)
	CreateWorkout(req *CreateWorkoutRequest) (*WorkoutResponse, error)
	GetWorkoutByID(id uint) (*WorkoutResponse, error)
	ListWorkouts(query *PaginationQuery) (*PaginatedResponse[WorkoutResponse], error)
	UpdateWorkout(id uint, req *UpdateWorkoutRequest) (*WorkoutResponse, error)
	DeleteWorkout(id uint) error
}

type workoutService struct {
	db *gorm.DB
}

func NewWorkoutService(db *gorm.DB) WorkoutService {
	return &workoutService{db: db}
}

// --- Session Logic ---

func sessionTimers(sessionID uint, inputs []CreateTimerRequest) []Timer {
	timers := make([]Timer, len(inputs))
	for i, t := range inputs {
		timers[i] = Timer{
			SessionID:   sessionID,
			Name:        t.Name,
			Duration:    t.Duration,
			Color:       t.Color,
			Description: t.Description,
			ImageURL:    t.ImageURL,
			LookupName:  t.LookupName,
		}
	}
	return timers
}

func (s *workoutService) CreateSession(req *CreateSessionRequest) (*SessionResponse, error) {
	session := Session{
		Name:                 req.Name,
		Description:          req.Description,
		Rounds:               req.Rounds,
		Cycles:               req.Cycles,
		CycleRestDuration:    req.CycleRestDuration,
		RoundPrepareDuration: req.RoundPrepareDuration,
		Timers:               sessionTimers(0, req.Timers),
	}

	if err := s.db.Create(&session).Error; err != nil {
		return nil, err
	}

	return mapSessionToResponse(&session), nil
}

func (s *workoutService) GetSessionByID(id uint) (*SessionResponse, error) {
	var session Session
	if err := preloadSessionTimers(s.db).First(&session, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("session not found")
		}
		return nil, err
	}
	return mapSessionToResponse(&session), nil
}

func (s *workoutService) ListSessions(query *PaginationQuery) (*PaginatedResponse[SessionResponse], error) {
	return listPage(s.db, query, func(db *gorm.DB) *gorm.DB {
		return preloadSessionTimers(db).Order("library_position ASC, id DESC")
	}, mapSessionToResponse)
}

var errLibraryChanged = errors.New("session library changed; reload before reordering")

func (s *workoutService) ReorderSessions(ids []uint) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		var sessions []Session
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id", "library_position").Order("id").Find(&sessions).Error; err != nil {
			return err
		}
		positions := make(map[uint]int, len(ids))
		for i, id := range ids {
			positions[id] = i + 1
		}
		if len(positions) != len(sessions) || len(ids) != len(sessions) {
			return errLibraryChanged
		}
		for _, session := range sessions {
			position, ok := positions[session.ID]
			if !ok {
				return errLibraryChanged
			}
			if position != session.LibraryPosition {
				if err := tx.Model(&session).UpdateColumn("library_position", position).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *workoutService) UpdateSession(id uint, req *UpdateSessionRequest) (*SessionResponse, error) {
	var session Session
	if err := preloadSessionTimers(s.db).First(&session, id).Error; err != nil {
		return nil, errors.New("session not found")
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if req.Name != nil {
			session.Name = *req.Name
		}
		if req.Description != nil {
			session.Description = *req.Description
		}
		if req.Rounds != nil {
			session.Rounds = *req.Rounds
		}
		if req.Cycles != nil {
			session.Cycles = *req.Cycles
		}
		if req.CycleRestDuration != nil {
			session.CycleRestDuration = *req.CycleRestDuration
		}
		if req.RoundPrepareDuration != nil {
			session.RoundPrepareDuration = *req.RoundPrepareDuration
		}

		if req.Timers != nil {
			// Replace existing timers
			if err := tx.Where("session_id = ?", session.ID).Delete(&Timer{}).Error; err != nil {
				return err
			}
			session.Timers = sessionTimers(session.ID, req.Timers)
		}

		return tx.Omit("LibraryPosition").Save(&session).Error
	})

	if err != nil {
		return nil, err
	}

	return mapSessionToResponse(&session), nil
}

func (s *workoutService) DeleteSession(id uint) error {
	result := s.db.Delete(&Session{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("session not found")
	}
	return nil
}

// --- Workout Assembly Logic ---

func (s *workoutService) ImportWorkout(req *ImportWorkoutRequest) (*WorkoutResponse, error) {
	var workout *WorkoutResponse
	err := s.db.Transaction(func(tx *gorm.DB) error {
		service := NewWorkoutService(tx)
		create := CreateWorkoutRequest{Name: req.Name}
		for i := range req.Sessions {
			session, err := service.CreateSession(&req.Sessions[i])
			if err != nil {
				return err
			}
			create.SessionIDs = append(create.SessionIDs, session.ID)
		}
		var err error
		workout, err = service.CreateWorkout(&create)
		return err
	})
	if err != nil {
		return nil, err
	}
	return workout, nil
}

func (s *workoutService) CreateWorkout(req *CreateWorkoutRequest) (*WorkoutResponse, error) {
	workout := Workout{
		Name: req.Name,
	}

	for i, sessID := range req.SessionIDs {
		workout.Sessions = append(workout.Sessions, WorkoutSession{
			SessionID: sessID,
			Order:     i + 1,
		})
	}

	if err := s.db.Create(&workout).Error; err != nil {
		return nil, err
	}

	return s.GetWorkoutByID(workout.ID)
}

func (s *workoutService) GetWorkoutByID(id uint) (*WorkoutResponse, error) {
	var workout Workout
	if err := preloadWorkoutSessions(s.db).First(&workout, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("workout not found")
		}
		return nil, err
	}

	return mapWorkoutToResponse(&workout), nil
}

func (s *workoutService) ListWorkouts(query *PaginationQuery) (*PaginatedResponse[WorkoutResponse], error) {
	return listPage(s.db, query, preloadWorkoutSessions, mapWorkoutToResponse)
}

func (s *workoutService) UpdateWorkout(id uint, req *UpdateWorkoutRequest) (*WorkoutResponse, error) {
	var workout Workout
	if err := s.db.First(&workout, id).Error; err != nil {
		return nil, errors.New("workout not found")
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if req.Name != nil {
			workout.Name = *req.Name
			if err := tx.Save(&workout).Error; err != nil {
				return err
			}
		}

		if req.SessionIDs != nil {
			// Clear existing session mappings and rebuild order
			if err := tx.Where("workout_id = ?", workout.ID).Delete(&WorkoutSession{}).Error; err != nil {
				return err
			}

			for i, sessID := range req.SessionIDs {
				ws := WorkoutSession{
					WorkoutID: workout.ID,
					SessionID: sessID,
					Order:     i + 1,
				}
				if err := tx.Create(&ws).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return s.GetWorkoutByID(workout.ID)
}

func (s *workoutService) DeleteWorkout(id uint) error {
	result := s.db.Delete(&Workout{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("workout not found")
	}
	return nil
}

func preloadSessionTimers(db *gorm.DB) *gorm.DB {
	return db.Preload("Timers", orderTimers)
}

func orderTimers(db *gorm.DB) *gorm.DB {
	return db.Order("timers.id ASC")
}

func preloadWorkoutSessions(db *gorm.DB) *gorm.DB {
	return db.Preload("Sessions", func(db *gorm.DB) *gorm.DB {
		return db.Order(`"workout_sessions"."order" ASC`)
	}).Preload("Sessions.Session").Preload("Sessions.Session.Timers", orderTimers)
}

func listPage[Model, Response any](
	db *gorm.DB,
	query *PaginationQuery,
	preload func(*gorm.DB) *gorm.DB,
	toResponse func(*Model) *Response,
) (*PaginatedResponse[Response], error) {
	filtered := db.Model(new(Model))
	if query.Search != "" {
		filtered = filtered.Where("name LIKE ?", "%"+query.Search+"%")
	}

	var total int64
	if err := filtered.Count(&total).Error; err != nil {
		return nil, err
	}

	var rows []Model
	offset := (query.Page - 1) * query.Limit
	if err := preload(filtered).Offset(offset).Limit(query.Limit).Find(&rows).Error; err != nil {
		return nil, err
	}

	responses := make([]Response, len(rows))
	for i := range rows {
		responses[i] = *toResponse(&rows[i])
	}
	return &PaginatedResponse[Response]{
		Data: responses,
		Meta: PaginatedMeta{
			TotalItems: total,
			TotalPages: int((total + int64(query.Limit) - 1) / int64(query.Limit)),
			Page:       query.Page,
			Limit:      query.Limit,
		},
	}, nil
}

func mapSessionToResponse(s *Session) *SessionResponse {
	timers := make([]TimerResponse, len(s.Timers))
	for i, t := range s.Timers {
		timers[i] = TimerResponse{
			ID:          t.ID,
			SessionID:   t.SessionID,
			Name:        t.Name,
			Duration:    t.Duration,
			Color:       t.Color,
			Description: t.Description,
			ImageURL:    t.ImageURL,
			LookupName:  t.LookupName,
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		}
	}

	return &SessionResponse{
		ID:                   s.ID,
		Name:                 s.Name,
		Description:          s.Description,
		Rounds:               s.Rounds,
		Cycles:               s.Cycles,
		CycleRestDuration:    s.CycleRestDuration,
		RoundPrepareDuration: s.RoundPrepareDuration,
		Timers:               timers,
		CreatedAt:            s.CreatedAt,
		UpdatedAt:            s.UpdatedAt,
	}
}

func mapWorkoutToResponse(w *Workout) *WorkoutResponse {
	sessions := make([]SessionResponse, len(w.Sessions))
	for i, ws := range w.Sessions {
		sessions[i] = *mapSessionToResponse(&ws.Session)
	}

	return &WorkoutResponse{
		ID:        w.ID,
		Name:      w.Name,
		Sessions:  sessions,
		CreatedAt: w.CreatedAt,
		UpdatedAt: w.UpdatedAt,
	}
}
