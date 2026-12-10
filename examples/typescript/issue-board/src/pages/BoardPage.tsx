import { BoardColumn } from "@/components/board/BoardColumn";
import { useBoard } from "@/hooks/useBoard";
import type { IssueStatus } from "@/types";

const statuses: readonly IssueStatus[] = ["open", "doing", "done"];

export function BoardPage() {
  const issues = useBoard();
  return (
    <main>
      {statuses.map((status) => (
        <BoardColumn
          key={status}
          title={status}
          issues={issues.filter((issue) => issue.status === status)}
        />
      ))}
    </main>
  );
}
