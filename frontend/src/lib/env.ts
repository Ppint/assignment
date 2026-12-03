import { z } from "zod";

const serverEnvSchema = z.object({
  BACKEND_URL: z.url(),
});

const clientEnvSchema = z.object({
  NEXT_PUBLIC_API_BASE_URL: z.url(),
});

export function getServerEnv() {
  return serverEnvSchema.parse({
    BACKEND_URL: process.env.BACKEND_URL,
  });
}

export function getClientEnv() {
  return clientEnvSchema.parse({
    NEXT_PUBLIC_API_BASE_URL: process.env.NEXT_PUBLIC_API_BASE_URL,
  });
}
