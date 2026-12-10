import { fetchIssues } from "@/services/boardApi";
import type { Issue } from "@/types";

let current: readonly Issue[] = [];

export function useBoard(): readonly Issue[] {
  return current;
}

export async function loadBoard(): Promise<readonly Issue[]> {
  current = await fetchIssues();
  return current;
}
