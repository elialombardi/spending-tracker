export type UserRole = "Admin" | "Writer" | "Reader";

export interface AuthSession {
  access_token: string;
  role: UserRole;
  expires_at: string;
  username?: string;
}

export interface UserCredentials {
  username: string;
  password: string;
}

export interface User {
  id: number;
  username: string;
  role: UserRole;
  disabled: boolean;
  created_at: string;
  updated_at: string;
}
