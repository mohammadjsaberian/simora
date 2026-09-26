import {apiRequest} from "@/services/api-client";
import type {BusinessProfile, BusinessSetupInput} from "./types";

export const businessApi = {
  profile: () => apiRequest<BusinessProfile>("/business/profile"),
  completeSetup: (input: BusinessSetupInput) => apiRequest<BusinessProfile>("/business/setup", {
    method: "PUT",
    body: JSON.stringify(input)
  })
};
