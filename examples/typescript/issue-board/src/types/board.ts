export type IssueStatus = "open" | "doing" | "done";

export type Issue = {
  readonly id: string;
  readonly title: string;
  readonly status: IssueStatus;
};
