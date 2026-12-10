import type { Board, Task } from "@shared/types";

import { fetchTasks } from "../backend/service.js";

export type BoardView = {
  readonly board: Board;
  readonly remaining: number;
};

export function createBoard(name: string): Board {
  return { name, tasks: [] };
}

export function countRemaining(tasks: readonly Task[]): number {
  return tasks.filter((task) => !task.done).length;
}

export function viewBoard(board: Board): BoardView {
  return { board, remaining: countRemaining(board.tasks) };
}

export async function loadBoard(name: string): Promise<BoardView> {
  const tasks = await fetchTasks();
  return viewBoard({ name, tasks });
}
