export const endpoints = {
  listLocations: { method: "GET", path: "/api/locations" },
  getLocation: { method: "GET", path: "/api/locations/:id" },
  createLocation: { method: "POST", path: "/api/locations" },
  updateLocation: { method: "PUT", path: "/api/locations/:id" },
  deleteLocation: { method: "DELETE", path: "/api/locations/:id" },

  // Tags
  listTags: { method: "GET", path: "/api/tags" },
  createTag: { method: "POST", path: "/api/tags" },
  renameTag: { method: "PATCH", path: "/api/tags/:name" },
  deleteTag: { method: "DELETE", path: "/api/tags/:name" },
  toggleLocationTag: { method: "POST", path: "/api/locations/:id/tags" },
};
