import { create } from 'zustand';
import type { DisplayMode } from '@/types';

interface ModeState {
  mode: DisplayMode;
  toggle: () => void;
  setMode: (mode: DisplayMode) => void;
}

const storedMode = localStorage.getItem('mes_display_mode') as DisplayMode | null;

export const useModeStore = create<ModeState>((set) => ({
  mode: storedMode || 'simple',

  toggle: () =>
    set((state) => {
      const next = state.mode === 'simple' ? 'detail' : 'simple';
      localStorage.setItem('mes_display_mode', next);
      return { mode: next };
    }),

  setMode: (mode: DisplayMode) => {
    localStorage.setItem('mes_display_mode', mode);
    set({ mode });
  },
}));
