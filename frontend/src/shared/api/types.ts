export interface ApiError extends Error {
  code?:
    | "AUTH_REQUIRED"
    | "FORBIDDEN"
    | "API_ERROR"
    | "AUTH_INVALID"
    | "MFA_REQUIRED"
    | "MFA_INVALID"
    | "MFA_RATE_LIMITED"
    | "AUTH_LOGIN_FAILED";
  status?: number;
  body?: string;
}
