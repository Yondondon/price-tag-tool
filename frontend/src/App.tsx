import { useEffect, useState } from "react";
import { CircleAlert, CircleCheck, FileText, Loader2 } from "lucide-react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";

import {
  PriceTagService,
  type ConvertResult,
  type GridInfo,
} from "../bindings/github.com/Yondondon/price-tag-tool/internal/service";

type Mode = "grid" | "template";
type GridHint = { w: number; h: number; info: GridInfo };

const CALC_DEBOUNCE_MS = 200;

function fileName(path: string): string {
  return path.split(/[\\/]/).pop() ?? path;
}

function errorMessage(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

function plural(n: number, one: string, many: string): string {
  return `${n} ${n === 1 ? one : many}`;
}

export default function App() {
  const [inputPath, setInputPath] = useState("");
  const [mode, setMode] = useState<Mode>("grid");
  const [width, setWidth] = useState("80");
  const [height, setHeight] = useState("60");
  const [gridHint, setGridHint] = useState<GridHint | null>(null);
  const [converting, setConverting] = useState(false);
  const [result, setResult] = useState<ConvertResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const w = Number(width);
  const h = Number(height);
  const sizeValid = w > 0 && h > 0;

  useEffect(() => {
    if (mode !== "grid" || !(w > 0) || !(h > 0)) return;

    let cancelled = false;
    const timer = setTimeout(() => {
      PriceTagService.CalcGrid(w, h)
        .then((info) => {
          if (!cancelled) setGridHint({ w, h, info });
        })
        .catch(() => {
          if (!cancelled) setGridHint(null);
        });
    }, CALC_DEBOUNCE_MS);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [mode, w, h]);

  const grid = gridHint && gridHint.w === w && gridHint.h === h ? gridHint.info : null;
  const gridFits = grid !== null && grid.cols > 0 && grid.rows > 0;
  const canConvert =
    inputPath !== "" && !converting && (mode === "template" || (sizeValid && gridFits));

  function resetOutcome() {
    setResult(null);
    setError(null);
  }

  async function handleSelectFile() {
    try {
      const path = await PriceTagService.SelectInputFile();
      if (path) {
        setInputPath(path);
        resetOutcome();
      }
    } catch (e) {
      setError(errorMessage(e));
    }
  }

  async function handleConvert() {
    setConverting(true);
    resetOutcome();
    try {
      const res = await PriceTagService.Convert({
        inputPath,
        mode,
        tagWidthMm: w,
        tagHeightMm: h,
      });
      setResult(res);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setConverting(false);
    }
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-md flex-col gap-6 p-6 pt-20">
      <section className="space-y-2">
        <Label>Select a file</Label>
        <div className="flex items-center gap-3">
          <Button variant="outline" onClick={handleSelectFile} disabled={converting}>
            <FileText />
            {inputPath ? "Change file" : "Choose file"}
          </Button>
          <span
            className="min-w-0 flex-1 truncate text-sm text-muted-foreground"
            title={inputPath || undefined}
          >
            {inputPath ? fileName(inputPath) : "No file selected"}
          </span>
        </div>
      </section>

      <section className="space-y-4">
        <Tabs
          value={mode}
          onValueChange={(v) => {
            setMode(v as Mode);
            resetOutcome();
          }}
        >
          <TabsList className="w-full">
            <TabsTrigger value="grid" className="flex-1">
              Auto grid
            </TabsTrigger>
            <TabsTrigger value="template" className="flex-1">
              Template
            </TabsTrigger>
          </TabsList>
        </Tabs>

        {mode === "grid" ? (
          <div className="space-y-3">
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <Label htmlFor="tag-width">Tag width (mm)</Label>
                <Input
                  id="tag-width"
                  type="number"
                  inputMode="decimal"
                  min="0"
                  step="0.1"
                  value={width}
                  onChange={(e) => {
                    setWidth(e.target.value);
                    resetOutcome();
                  }}
                />
              </div>
              <div className="space-y-2">
                <Label htmlFor="tag-height">Tag height (mm)</Label>
                <Input
                  id="tag-height"
                  type="number"
                  inputMode="decimal"
                  min="0"
                  step="0.1"
                  value={height}
                  onChange={(e) => {
                    setHeight(e.target.value);
                    resetOutcome();
                  }}
                />
              </div>
            </div>
            <GridHintText sizeValid={sizeValid} grid={grid} />
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">
            Fixed template: 3 columns × 7 rows, 63.5 × 38.1 mm per tag, 21 tags per sheet.
            No cut lines.
          </p>
        )}
      </section>

      <Button size="lg" onClick={handleConvert} disabled={!canConvert}>
        {converting && <Loader2 className="animate-spin" />}
        {converting ? "Converting…" : "Convert"}
      </Button>

      {result && (
        <Alert>
          <CircleCheck />
          <AlertTitle>Done</AlertTitle>
          <AlertDescription>
            <p>
              {plural(result.inputPages, "tag", "tags")} placed on{" "}
              {plural(result.outputPages, "sheet", "sheets")} ({result.perSheet} per sheet).
            </p>
            <p className="break-all">Saved to {result.outputPath}</p>
          </AlertDescription>
        </Alert>
      )}

      {error && (
        <Alert variant="destructive">
          <CircleAlert />
          <AlertTitle>Conversion failed</AlertTitle>
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
    </main>
  );
}

function GridHintText({ sizeValid, grid }: { sizeValid: boolean; grid: GridInfo | null }) {
  if (!sizeValid) {
    return <p className="text-sm text-destructive">Enter a width and height greater than 0.</p>;
  }
  if (!grid) {
    return <p className="text-sm text-muted-foreground">&nbsp;</p>;
  }
  if (grid.cols === 0 || grid.rows === 0) {
    return <p className="text-sm text-destructive">This tag does not fit on an A4 sheet.</p>;
  }
  return (
    <p className="text-sm text-muted-foreground">
      {plural(grid.cols, "column", "columns")} × {plural(grid.rows, "row", "rows")},{" "}
      {grid.cols * grid.rows} per sheet
    </p>
  );
}
