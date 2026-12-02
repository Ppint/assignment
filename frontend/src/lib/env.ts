import { z } from "zod";

const envSchema = z.object({
  BACKEND_URL: z.url()
});

export const env = envSchema.parse({
  BACKEND_URL: process.env.BACKEND_URL,
});
