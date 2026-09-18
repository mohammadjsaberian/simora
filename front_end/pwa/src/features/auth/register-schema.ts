import {z} from "zod";

export function createRegisterSchema(messages: {
  invalidEmail: string;
  passwordInvalid: string;
  passwordMismatch: string;
}) {
  return z.object({
    email: z.email(messages.invalidEmail),
    password: z.string().min(8, messages.passwordInvalid).max(72, messages.passwordInvalid)
      .regex(/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^A-Za-z0-9])\S+$/, messages.passwordInvalid),
    confirmPassword: z.string().min(1, messages.passwordInvalid)
  }).refine((values) => values.password === values.confirmPassword, {
    path: ["confirmPassword"],
    message: messages.passwordMismatch
  });
}
