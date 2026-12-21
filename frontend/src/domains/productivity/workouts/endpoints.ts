export const endpoints = {
  listSessions: { method: "GET", path: "/api/sessions" },
  reorderSessions: { method: "PUT", path: "/api/sessions/order" },
  getSession: { method: "GET", path: "/api/sessions/:id" },
  createSession: { method: "POST", path: "/api/sessions" },
  updateSession: { method: "PUT", path: "/api/sessions/:id" },
  deleteSession: { method: "DELETE", path: "/api/sessions/:id" },

  // Workouts
  listWorkouts: { method: "GET", path: "/api/workouts" },
  getWorkout: { method: "GET", path: "/api/workouts/:id" },
  createWorkout: { method: "POST", path: "/api/workouts" },
  importWorkout: { method: "POST", path: "/api/workouts/import" },
  updateWorkout: { method: "PUT", path: "/api/workouts/:id" },
  deleteWorkout: { method: "DELETE", path: "/api/workouts/:id" },
};
