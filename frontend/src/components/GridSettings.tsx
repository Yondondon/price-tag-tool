import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { GridInfo } from "@/lib/bindings";

type Props = {
  width: string;
  height: string;
  sizeValid: boolean;
  grid: GridInfo | null;
  onWidthChange: (value: string) => void;
  onHeightChange: (value: string) => void;
};

export function GridSettings({
  width,
  height,
  sizeValid,
  grid,
  onWidthChange,
  onHeightChange,
}: Props) {
  return (
    <div className="space-y-3">
      <div className="grid grid-cols-2 gap-3">
        <SizeInput id="tag-width" label="Ширина цінника (мм)" value={width} onChange={onWidthChange} />
        <SizeInput id="tag-height" label="Висота цінника (мм)" value={height} onChange={onHeightChange} />
      </div>
      <GridHint sizeValid={sizeValid} grid={grid} />
    </div>
  );
}

type SizeInputProps = {
  id: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
};

function SizeInput({ id, label, value, onChange }: SizeInputProps) {
  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        type="number"
        inputMode="decimal"
        min="0"
        step="0.1"
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
    </div>
  );
}

function GridHint({ sizeValid, grid }: { sizeValid: boolean; grid: GridInfo | null }) {
  if (!sizeValid) {
    return <p className="text-sm text-destructive">Введіть ширину й висоту, більші за 0.</p>;
  }
  if (!grid) {
    return <p className="text-sm text-muted-foreground">&nbsp;</p>;
  }
  if (grid.cols === 0 || grid.rows === 0) {
    return <p className="text-sm text-destructive">Цінник не вміщується на аркуш A4.</p>;
  }
  return (
    <p className="text-sm text-muted-foreground">
      Колонок: {grid.cols}, рядків: {grid.rows}, на аркуші: {grid.cols * grid.rows}
    </p>
  );
}
