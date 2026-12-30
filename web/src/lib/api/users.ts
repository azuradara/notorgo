export type Role = "admin" | "editor" | "viewer";
export type Scope = "read" | "write" | "send";

export interface User {
  id: number;
  email: string;
  role: Role;
  invited: boolean;
  created_at: string;
  last_login_at: string | null;
}

export interface Visitor extends User {
  default_locale: string;
}

export interface ApiKey {
  id: number;
  name: string;
  scopes: Scope[];
  created_at: string;
  last_used_at: string | null;
}
