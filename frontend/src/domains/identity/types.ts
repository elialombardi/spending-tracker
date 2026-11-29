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
  id?: number;
  username: string;
  role: UserRole;
  password?: string;
  active?: boolean;
}
