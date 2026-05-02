import { create } from 'zustand';
import type { User } from '@/types';

interface AuthState {
  token: string | null;
  user: User | null;
  isLoggedIn: boolean;
  login: (token: string, user?: User | null) => void;
  logout: () => void;
  setUser: (user: User) => void;
}

const storedToken = localStorage.getItem('mes_token');
let storedUser: User | null = null;
try {
  const raw = localStorage.getItem('mes_user');
  if (raw) storedUser = JSON.parse(raw);
} catch {
  localStorage.removeItem('mes_user');
}

export const useAuthStore = create<AuthState>((set) => ({
  token: storedToken || null,
  user: storedUser,
  isLoggedIn: !!storedToken,

  login: (token: string, user?: User | null) => {
    localStorage.setItem('mes_token', token);
    if (user) {
      localStorage.setItem('mes_user', JSON.stringify(user));
    }
    set({ token, user: user || null, isLoggedIn: true });
  },

  logout: () => {
    localStorage.removeItem('mes_token');
    localStorage.removeItem('mes_user');
    set({ token: null, user: null, isLoggedIn: false });
  },

  setUser: (user: User) => {
    localStorage.setItem('mes_user', JSON.stringify(user));
    set({ user });
  },
}));
