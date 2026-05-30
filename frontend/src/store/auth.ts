import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import { User } from '@/types';

interface AuthState {
  token: string | null;
  user: User | null;
  setToken: (token: string) => void;
  setUser: (user: User) => void;
  logout: () => void;
  isHRD: boolean;
  isHRBP: boolean;
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, _get) => ({
      token: null,
      user: null,
      isHRD: false,
      isHRBP: false,
      setToken: (token) => {
        set({ token });
      },
      setUser: (user) => {
        set({
          user,
          isHRD: user.role === 'hrd',
          isHRBP: user.role === 'hrbp',
        });
      },
      logout: () => {
        set({
          token: null,
          user: null,
          isHRD: false,
          isHRBP: false,
        });
      },
    }),
    {
      name: 'auth-storage',
    }
  )
);
