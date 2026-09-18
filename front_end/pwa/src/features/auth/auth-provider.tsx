"use client";

import {createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode} from "react";
import {clearTokens, readAccessToken, saveTokens} from "@/services/auth-storage";
import {login as loginRequest, register as registerRequest} from "./api";
import type {LoginInput, RegisterInput, RegistrationDraft} from "./types";

interface AuthContextValue {
  authenticated: boolean;
  hydrated: boolean;
  registrationDraft: RegistrationDraft | null;
  setRegistrationDraft(draft: RegistrationDraft | null): void;
  login(input: LoginInput): Promise<void>;
  register(input: RegisterInput): Promise<void>;
  logout(): void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({children}: {children: ReactNode}) {
  const [authenticated, setAuthenticated] = useState(false);
  const [hydrated, setHydrated] = useState(false);
  const [registrationDraft, setRegistrationDraft] = useState<RegistrationDraft | null>(null);

  const logout = useCallback(() => {
    clearTokens();
    setAuthenticated(false);
  }, []);

  useEffect(() => {
	let active = true;
	queueMicrotask(() => {
	  if (!active) return;
	  setAuthenticated(Boolean(readAccessToken()));
	  setHydrated(true);
	});
    window.addEventListener("simora:unauthorized", logout);
	return () => {
	  active = false;
	  window.removeEventListener("simora:unauthorized", logout);
	};
  }, [logout]);

  const login = useCallback(async (input: LoginInput) => {
    const result = await loginRequest(input);
    saveTokens(result.auth.access_token, result.auth.refresh_token);
    setAuthenticated(true);
  }, []);

  const register = useCallback(async (input: RegisterInput) => {
    const result = await registerRequest(input);
    saveTokens(result.auth.access_token, result.auth.refresh_token);
    setRegistrationDraft(null);
    setAuthenticated(true);
  }, []);

  const value = useMemo(() => ({
    authenticated, hydrated, registrationDraft, setRegistrationDraft, login, register, logout
  }), [authenticated, hydrated, registrationDraft, login, register, logout]);
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const value = useContext(AuthContext);
  if (!value) throw new Error("useAuth must be used within AuthProvider");
  return value;
}
