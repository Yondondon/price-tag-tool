import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { Mode } from "@/lib/bindings";

type Props = {
  mode: Mode;
  onChange: (mode: Mode) => void;
};

export function ModeTabs({ mode, onChange }: Props) {
  return (
    <Tabs value={mode} onValueChange={(value) => onChange(value as Mode)}>
      <TabsList className="w-full">
        <TabsTrigger value="grid" className="flex-1">
          Автосітка
        </TabsTrigger>
        <TabsTrigger value="template" className="flex-1">
          Шаблон
        </TabsTrigger>
      </TabsList>
    </Tabs>
  );
}
