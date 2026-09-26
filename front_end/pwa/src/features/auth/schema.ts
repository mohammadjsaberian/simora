import {z} from "zod";

export function createLoginSchema(messages: {invalidEmail: string; passwordRequired: string}) {
  return z.object({
    email: z.email(messages.invalidEmail),
    password: z.string().min(1, messages.passwordRequired)
  });
}
