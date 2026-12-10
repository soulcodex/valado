import { Badge } from "@/components/ui/Badge";
import type { Issue } from "@/types";

import { IssueCard } from "./IssueCard";

type BoardColumnProps = {
  readonly title: string;
  readonly issues: readonly Issue[];
};

export function BoardColumn({ title, issues }: BoardColumnProps) {
  return (
    <section>
      <h2>
        {title} <Badge label={`${issues.length}`} />
      </h2>
      {issues.map((issue) => (
        <IssueCard key={issue.id} issue={issue} />
      ))}
    </section>
  );
}
