export const endpoints = {
  listTasks: { method: "GET", path: "/api/tasks" },
  createTask: { method: "POST", path: "/api/tasks" },
  listProjects: { method: "GET", path: "/api/projects" },
  createProject: { method: "POST", path: "/api/projects" },
  assignProjectToTasks: { method: "POST", path: "/api/tasks/assign-project" },
};
