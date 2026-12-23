import { useEffect, useState } from "react";

import { PriceTagService, type TemplateInfo } from "@/lib/bindings";

const mm = new Intl.NumberFormat("uk-UA");

export function TemplateDetails() {
  const [info, setInfo] = useState<TemplateInfo | null>(null);

  useEffect(() => {
    PriceTagService.TemplateInfo()
      .then(setInfo)
      .catch(() => setInfo(null));
  }, []);

  return (
    <p className="text-sm text-muted-foreground">
      {info ? (
        <>
          Колонок: {info.cols}, рядків: {info.rows}, на аркуші: {info.cols * info.rows}. Розмір
          цінника: {mm.format(info.tagWidthMm)} × {mm.format(info.tagHeightMm)} мм. Без ліній різу.
        </>
      ) : (
        <>&nbsp;</>
      )}
    </p>
  );
}
