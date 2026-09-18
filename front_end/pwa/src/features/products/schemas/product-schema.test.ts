import {describe, expect, it} from "vitest";
import {createProductSchema} from "./product-schema";

const schema = createProductSchema({
  nameRequired: "required",
  nameTooLong: "too long",
  categoryRequired: "category required",
  amountInvalid: "invalid amount"
});

describe("product schema", () => {
  it("accepts a normalized product input", () => {
    const result = schema.parse({
      name: "  Product  ", description: "  Description  ", categoryId: 12,
      unitPrice: 1200, unitCost: 700, status: "ACTIVE"
    });
    expect(result.name).toBe("Product");
    expect(result.categoryId).toBe(12);
  });

  it("rejects negative or fractional monetary amounts", () => {
    expect(schema.safeParse({name: "Product", description: "", categoryId: 12, unitPrice: -1, unitCost: 1, status: "ACTIVE"}).success).toBe(false);
    expect(schema.safeParse({name: "Product", description: "", categoryId: 12, unitPrice: 1.5, unitCost: 1, status: "ACTIVE"}).success).toBe(false);
    expect(schema.safeParse({name: "Product", description: "", categoryId: 0, unitPrice: 1, unitCost: 1, status: "ACTIVE"}).success).toBe(false);
  });
});
