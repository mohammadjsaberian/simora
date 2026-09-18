import {z} from "zod";

export function createBusinessNameSchema(message: string) {
  return z.string().trim().min(3, message).max(255, message);
}

export function createBusinessSettingsSchema(messages: {country: string; currency: string; timezone: string}) {
  return z.object({
    country: z.string().length(2, messages.country),
    currency: z.string().length(3, messages.currency),
    timezone: z.string().min(1, messages.timezone)
  });
}
