import { getServerEnv } from "@/lib/env";

export async function POST(request: Request) {
  const { BACKEND_URL } = getServerEnv();

  try {
    const response = await fetch(new URL("/api/lint", BACKEND_URL), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: await request.text(),
      cache: "no-store",
    });
    const result = await response.text();

    return new Response(result, {
      status: response.status,
      headers: {
        "Content-Type":
          response.headers.get("Content-Type") ?? "application/json",
      },
    });
  } catch (error) {
    console.error("Could not reach the lint API.", error);
    return new Response(
      JSON.stringify({ error: "Could not reach the lint API." }),
      { status: 500, headers: { "Content-Type": "application/json" } },
    );
  }
}
