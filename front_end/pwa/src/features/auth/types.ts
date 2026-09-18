export interface LoginInput {
  email: string;
  password: string;
}

export interface LoginResponse {
  auth: {access_token: string; refresh_token: string};
  user: {id: number; email?: string};
}

export interface RegistrationDraft {
  email: string;
  password: string;
}

export interface RegisterInput extends RegistrationDraft {
  tenantName: string;
  tenantType: "retail" | "food_and_beverage" | "other";
}

export interface RegisterResponse extends LoginResponse {
  tenant: {id: number; name: string; businessType: string};
}
