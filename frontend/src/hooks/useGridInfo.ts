import { useEffect, useState } from "react";

import { PriceTagService, type GridInfo } from "@/lib/bindings";

const DEBOUNCE_MS = 200;

/** Grid for the given tag size in mm, or null while it is unknown. */
export function useGridInfo(width: number, height: number): GridInfo | null {
  const [latest, setLatest] = useState<{ width: number; height: number; info: GridInfo } | null>(
    null,
  );

  useEffect(() => {
    if (!(width > 0) || !(height > 0)) return;

    let cancelled = false;
    const timer = setTimeout(() => {
      PriceTagService.CalcGrid(width, height)
        .then((info) => {
          if (!cancelled) setLatest({ width, height, info });
        })
        .catch(() => {
          if (!cancelled) setLatest(null);
        });
    }, DEBOUNCE_MS);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [width, height]);

  // Ignore a result that belongs to a previous size.
  return latest?.width === width && latest.height === height ? latest.info : null;
}
