export const endpoints = {
  listUsers: { method: "GET", path: "/api/users" },
  getUser: { method: "GET", path: "/api/users/:id" },
  getUserByUsername: { method: "GET", path: "/api/users/username/:username" },
  createUser: { method: "POST", path: "/api/users" },
  updateUser: { method: "PUT", path: "/api/users/:id" },
  deleteUser: { method: "DELETE", path: "/api/users/:id" },
  login: { method: "POST", path: "/api/auth/login" },
};
