import { getIssues } from "@/lib/http";
import type { Issue } from "@/types";

export function fetchIssues(): Promise<readonly Issue[]> {
  return getIssues("/issues");
}
