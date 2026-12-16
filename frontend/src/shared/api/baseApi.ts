import {
  createApi,
  fetchBaseQuery,
  BaseQueryFn,
  FetchArgs,
  FetchBaseQueryError,
} from "@reduxjs/toolkit/query/react";
import { API_BASE } from "../config";
import { ensureAuthenticated, logout } from "../../domains/identity/session/auth";

// Custom base query that adds auth and handles 401/403
const baseQuery = fetchBaseQuery({
  baseUrl: `${API_BASE}/api`,
  prepareHeaders: async (headers) => {
    const session = await ensureAuthenticated();
    if (session?.access_token) {
      headers.set("Authorization", `Bearer ${session.access_token}`);
    }
    return headers;
  },
});

const wrappedBaseQuery: BaseQueryFn<
  string | FetchArgs,
  unknown,
  FetchBaseQueryError
> = async (args, api, extraOptions) => {
  const result = await baseQuery(args, api, extraOptions);

  if (result.error) {
    const { status } = result.error;
    if (status === 401) {
      logout("Your session expired. Please sign in again.");
      return {
        error: {
          status: 401,
          data: { message: "Authentication is required." },
        },
      };
    }
    if (status === 403) {
      const body = result.error.data;
      let message = "You do not have permission to perform that action.";
      if (body && typeof body === "object") {
        // Cast to a record to safely access common error fields
        const data = body as Record<string, any>;
        message =
          data.title || data.detail || data.message || JSON.stringify(body);
      } else if (typeof body === "string") {
        message = body;
      }
      return {
        error: {
          status: 403,
          data: { message },
        },
      };
    }
    // For other errors, keep as is
  }

  return result;
};

export const baseApi = createApi({
  reducerPath: "baseApi",
  baseQuery: wrappedBaseQuery,
  endpoints: () => ({}),
  tagTypes: [
    "Location",
    "LocationTag",
    "Fuel",
    "Diary",
    "Calendar",
    "Channels",
    "Videos",
    "Tags",
    "Sync",
    "MarketplaceSearch",
    "RegisteredDevice"
  ],
});
