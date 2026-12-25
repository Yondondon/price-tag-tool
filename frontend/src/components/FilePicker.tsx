import { FileText } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { fileName } from "@/lib/path";

type Props = {
  path: string;
  /** Why the selected file does not suit the current mode. */
  problem: string | null;
  disabled: boolean;
  onSelect: () => void;
};

export function FilePicker({ path, problem, disabled, onSelect }: Props) {
  return (
    <section className="space-y-2">
      <Label>Файл із цінниками</Label>
      <div className="flex items-center gap-3">
        <Button variant="outline" onClick={onSelect} disabled={disabled}>
          <FileText />
          {path ? "Змінити файл" : "Вибрати файл"}
        </Button>
        <span
          className="min-w-0 flex-1 truncate text-sm text-muted-foreground"
          title={path || undefined}
        >
          {path ? fileName(path) : "Файл не вибрано"}
        </span>
      </div>
      {problem && <p className="text-sm text-destructive">{problem}</p>}
    </section>
  );
}
