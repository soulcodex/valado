import type { Task } from "@shared/types";

export { createBoard, loadBoard, type BoardView } from "./board.js";

export async function openPreferences(): Promise<boolean> {
  const { compact } = await import("./preferences.js");
  return compact;
}
