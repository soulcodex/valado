import type { Issue, IssueStatus } from "@/types";

const statuses: readonly IssueStatus[] = ["open", "doing", "done"];

export async function getIssues(path: string): Promise<readonly Issue[]> {
  const response = await fetch(path);
  const payload: unknown = await response.json();
  if (!Array.isArray(payload)) {
    return [];
  }
  return payload.filter(isIssue);
}

function isIssue(value: unknown): value is Issue {
  if (typeof value !== "object" || value === null) {
    return false;
  }
  const record = value as Record<string, unknown>;
  return typeof record["id"] === "string"
    && typeof record["title"] === "string"
    && statuses.some((status) => status === record["status"]);
}
