import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import type { Template } from "@/lib/bindings";

type Props = {
  template: Template;
  onChange: (template: Template) => void;
};

export function TemplateTabs({ template, onChange }: Props) {
  return (
    <Tabs value={template} onValueChange={(value) => onChange(value as Template)}>
      <TabsList className="w-full" aria-label="Шаблон етикеток">
        <TabsTrigger value="3x7" className="flex-1">
          3×7
        </TabsTrigger>
        <TabsTrigger value="2x5" className="flex-1">
          2×5
        </TabsTrigger>
      </TabsList>
    </Tabs>
  );
}
