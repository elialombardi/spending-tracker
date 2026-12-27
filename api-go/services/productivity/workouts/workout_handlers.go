package workouts

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
)

// --- Workout Handlers ---

func (h *WorkoutHandler) ImportWorkout(c fiber.Ctx) error {
	var req ImportWorkoutRequest
	decoder := json.NewDecoder(bytes.NewReader(c.Body()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid workout JSON: " + err.Error()})
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Paste exactly one workout object."})
	}
	req.Name = strings.TrimSpace(req.Name)
	for i := range req.Sessions {
		session := &req.Sessions[i]
		session.Name = strings.TrimSpace(session.Name)
		for j := range session.Timers {
			timer := &session.Timers[j]
			timer.Name = strings.TrimSpace(timer.Name)
			timer.LookupName = strings.TrimSpace(timer.LookupName)
		}
	}
	if err := h.validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"message": err.Error()})
	}

	// The player expands all repetitions into an in-memory list before playback.
	remaining := 10000
	for _, session := range req.Sessions {
		if session.Rounds > remaining/session.Cycles/len(session.Timers) {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"message": "A workout can contain at most 10,000 timer intervals including repetitions."})
		}
		remaining -= session.Rounds * session.Cycles * len(session.Timers)
	}

	resp, err := h.service.ImportWorkout(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"message": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *WorkoutHandler) CreateWorkout(c fiber.Ctx) error {
	var req CreateWorkoutRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
	}

	if err := h.validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.service.CreateWorkout(&req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *WorkoutHandler) GetWorkoutByID(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID parameter"})
	}

	resp, err := h.service.GetWorkoutByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *WorkoutHandler) ListWorkouts(c fiber.Ctx) error {
	var query PaginationQuery
	if err := c.Bind().Query(&query); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid query params"})
	}
	query.SetDefaults()

	resp, err := h.service.ListWorkouts(&query)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *WorkoutHandler) UpdateWorkout(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID parameter"})
	}

	var req UpdateWorkoutRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON body"})
	}

	if err := h.validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": err.Error()})
	}

	resp, err := h.service.UpdateWorkout(uint(id), &req)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *WorkoutHandler) DeleteWorkout(c fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 32)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID parameter"})
	}

	if err := h.service.DeleteWorkout(uint(id)); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
