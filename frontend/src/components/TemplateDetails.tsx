import { useEffect, useState } from "react";

import { PriceTagService, type Template, type TemplateInfo } from "@/lib/bindings";

const mm = new Intl.NumberFormat("uk-UA");

export function TemplateDetails({ template }: { template: Template }) {
  const [info, setInfo] = useState<TemplateInfo | null>(null);

  useEffect(() => {
    let cancelled = false;
    PriceTagService.TemplateInfo(template)
      .then((info) => {
        if (!cancelled) setInfo(info);
      })
      .catch(() => {
        if (!cancelled) setInfo(null);
      });
    return () => {
      cancelled = true;
    };
  }, [template]);

  return (
    <div className="space-y-2 text-sm text-muted-foreground">
      <p>
        {info ? (
          <>
            Колонок: {info.cols}, рядків: {info.rows}, на аркуші: {info.cols * info.rows}. Розмір
            цінника:{" "}
            <span className="whitespace-nowrap">
              {mm.format(info.tagWidthMm)} × {mm.format(info.tagHeightMm)} мм
            </span>
            . Без ліній різу.
          </>
        ) : (
          <>&nbsp;</>
        )}
      </p>
      <p>
        Друкуйте в масштабі 100% (Actual size), не «Fit to page». Напрямні лотка притисніть впритул
        до паперу.
      </p>
    </div>
  );
}
