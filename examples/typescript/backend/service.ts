import type { Task } from "../shared/types.js";

export function fetchTasks(): Promise<readonly Task[]> {
  return Promise.resolve([]);
}
