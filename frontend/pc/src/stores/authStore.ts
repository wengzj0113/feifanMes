import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { User, LoginRequest } from '@/types';
import { authApi } from '@/services/api';

interface AuthState {
  token: string | null;
  refreshToken: string | null;
  user: User | null;
  isAuthenticated: boolean;
  login: (data: LoginRequest) => Promise<void>;
  logout: () => void;
  fetchMe: () => Promise<void>;
  refreshUser: () => Promise<void>;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      token: null,
      refreshToken: null,
      user: null,
      isAuthenticated: false,

      login: async (data: LoginRequest) => {
        const result = await authApi.login(data);
        set({
          token: result.accessToken,
          refreshToken: result.refreshToken,
          isAuthenticated: true,
        });
        try {
          const user = await authApi.me();
          set({ user });
        } catch {
          console.warn('[auth] fetch me after login failed');
        }
      },

      logout: () => {
        set({
          token: null,
          refreshToken: null,
          user: null,
          isAuthenticated: false,
        });
        window.location.href = '/login';
      },

      fetchMe: async () => {
        try {
          const user = await authApi.me();
          set({ user, isAuthenticated: true });
        } catch {
          set({ user: null, isAuthenticated: false });
        }
      },

      refreshUser: async () => {
        const state = get();
        if (!state.token) return;
        try {
          const user = await authApi.me();
          set({ user });
        } catch {
          console.warn('[auth] refreshUser failed');
        }
      },
    }),
    {
      name: 'auth-storage',
      partialize: (state) => ({
        token: state.token,
        refreshToken: state.refreshToken,
        user: state.user,
        isAuthenticated: state.isAuthenticated,
      }),
    },
  ),
);
