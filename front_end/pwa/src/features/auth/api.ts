import {apiRequest} from "@/services/api-client";
import type {LoginInput, LoginResponse, RegisterInput, RegisterResponse} from "./types";

export function login(input: LoginInput) {
  return apiRequest<LoginResponse>("/users/login", {
    method: "POST",
    body: JSON.stringify(input)
  }, false);
}

export function register(input: RegisterInput) {
  return apiRequest<RegisterResponse>("/users/register", {
    method: "POST",
    body: JSON.stringify(input)
  }, false);
}
