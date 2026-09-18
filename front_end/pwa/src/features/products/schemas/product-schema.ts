import {z} from "zod";

export interface ProductFormValues {
  name: string;
  description: string;
  categoryId: number;
  unitPrice: number;
  unitCost: number;
  status: "ACTIVE" | "INACTIVE";
}

export function createProductSchema(messages: {
  nameRequired: string;
  nameTooLong: string;
  categoryRequired: string;
  amountInvalid: string;
}) {
  const amount = z.number().int(messages.amountInvalid).nonnegative(messages.amountInvalid).finite(messages.amountInvalid);
  return z.object({
    name: z.string().trim().min(1, messages.nameRequired).max(255, messages.nameTooLong),
    description: z.string().trim(),
    categoryId: z.number().int().positive(messages.categoryRequired),
    unitPrice: amount,
    unitCost: amount,
    status: z.enum(["ACTIVE", "INACTIVE"])
  });
}
