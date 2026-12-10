import { useBoard } from "@/hooks/useBoard";

type BadgeProps = {
  readonly label: string;
};

export function Badge({ label }: BadgeProps) {
  const issues = useBoard();
  return (
    <span>
      {label} ({issues.length})
    </span>
  );
}
