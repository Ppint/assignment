"use client";

import { useMutation } from "@tanstack/react-query";
import axios from "axios";

import type {
	LintApiError,
	LintRequest,
	LintResponse,
} from "@/app/types/lint/POST";
import { getClientEnv } from "@/lib/env";

const { NEXT_PUBLIC_API_BASE_URL: BASE_URL } = getClientEnv();
const API_URL = new URL("/api/lint", BASE_URL).toString();

export function useLint() {
	const mutation = useMutation({
		mutationFn: async (request: LintRequest) => {
			const response = await axios.post<LintResponse>(API_URL, request);
			return response.data;
		},
	});

	return {
		data: mutation.data,
		errorMessage: getLintError(mutation.error),
		isPending: mutation.isPending,
		mutate: mutation.mutate,
		variables: mutation.variables,
	};
}

function getLintError(error: Error | null) {
	if (!error) return null;
	if (axios.isAxiosError<LintApiError>(error)) {
		return error.response?.data?.error ?? error.message;
	}
	return error.message;
}
