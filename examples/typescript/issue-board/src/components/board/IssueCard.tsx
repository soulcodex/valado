import type { Issue } from "@/types";

type IssueCardProps = {
  readonly issue: Issue;
};

export function IssueCard({ issue }: IssueCardProps) {
  return (
    <article>
      <h3>{issue.title}</h3>
      <p>{issue.status}</p>
    </article>
  );
}
