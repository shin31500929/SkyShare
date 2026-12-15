export interface User {
  id: string;
  username: string;
  display_name: string;
  bio: string;
  avatar_key: string;
  created_at: string;
  updated_at: string;
}

export interface TokenPair {
  access_token: string;
  refresh_token: string;
}

export interface LoginResponse extends TokenPair {
  user: User;
  is_new_user: boolean;
}

export type OAuthProvider = 'google' | 'x';

export type OAuthCredential =
  | { provider: 'google'; id_token: string; nonce?: string }
  | { provider: 'x'; code: string; code_verifier: string; redirect_uri: string };
