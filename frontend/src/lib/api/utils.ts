import type { ApiErrorBody } from '#lib/types/error.ts';

export async function parseJsonSafe<T = unknown>(res: Response): Promise<T> {
	try {
		return (await res.json()) as T;
	} catch {
		return {} as T;
	}
}

export async function parseJsonError(res: Response): Promise<ApiErrorBody> {
	return (await res.json()) as ApiErrorBody;
}
