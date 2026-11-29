export interface ApiError extends Error {
  code?:
    | "AUTH_REQUIRED"
    | "FORBIDDEN"
    | "API_ERROR"
    | "AUTH_INVALID"
    | "AUTH_LOGIN_FAILED";
  status?: number;
  body?: string;
}
