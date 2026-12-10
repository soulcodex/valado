export type TaskId = string;

export type Task = {
  readonly id: TaskId;
  readonly title: string;
  readonly done: boolean;
};

export type Board = {
  readonly name: string;
  readonly tasks: readonly Task[];
};
