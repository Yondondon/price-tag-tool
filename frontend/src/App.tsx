import { useState } from "react";
import { Loader2 } from "lucide-react";

import { ConvertSuccess, ErrorAlert } from "@/components/ConvertOutcome";
import { FilePicker } from "@/components/FilePicker";
import { GridSettings } from "@/components/GridSettings";
import { ModeTabs } from "@/components/ModeTabs";
import { TemplateDetails } from "@/components/TemplateDetails";
import { TemplateTabs } from "@/components/TemplateTabs";
import { Button } from "@/components/ui/button";
import { useGridInfo } from "@/hooks/useGridInfo";
import { PriceTagService, type ConvertResult, type Mode, type Template } from "@/lib/bindings";
import { errorMessage } from "@/lib/errors";
import { hasExtension } from "@/lib/path";

/** What is wrong with the selected file for the given mode, if anything. */
function fileProblem(path: string, mode: Mode, template: Template): string | null {
  if (path === "") return null;
  if (mode === "template" && template === "2x5") {
    return hasExtension(path, ".xlsx") ? null : "Для шаблону 2×5 потрібен файл .xlsx.";
  }
  return hasExtension(path, ".pdf") ? null : "Для цього режиму потрібен файл PDF.";
}

export default function App() {
  const [inputPath, setInputPath] = useState("");
  const [mode, setMode] = useState<Mode>("grid");
  const [template, setTemplate] = useState<Template>("3x7");
  const [width, setWidth] = useState("80");
  const [height, setHeight] = useState("60");
  const [converting, setConverting] = useState(false);
  const [result, setResult] = useState<ConvertResult | null>(null);
  const [error, setError] = useState<string | null>(null);

  const tagWidthMm = Number(width);
  const tagHeightMm = Number(height);
  const sizeValid = tagWidthMm > 0 && tagHeightMm > 0;
  const grid = useGridInfo(tagWidthMm, tagHeightMm);
  const gridFits = grid !== null && grid.cols > 0 && grid.rows > 0;
  const problem = fileProblem(inputPath, mode, template);
  const canConvert =
    inputPath !== "" &&
    problem === null &&
    !converting &&
    (mode === "template" || (sizeValid && gridFits));

  function resetOutcome() {
    setResult(null);
    setError(null);
  }

  /** Wraps a setter so that changing any input hides the previous outcome. */
  function withReset<T>(set: (value: T) => void) {
    return (value: T) => {
      set(value);
      resetOutcome();
    };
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
      setResult(await PriceTagService.Convert({ inputPath, mode, template, tagWidthMm, tagHeightMm }));
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setConverting(false);
    }
  }

  return (
    <main className="mx-auto flex min-h-screen max-w-md flex-col gap-6 p-6 pt-20">
      <FilePicker
        path={inputPath}
        problem={problem}
        disabled={converting}
        onSelect={handleSelectFile}
      />

      <section className="space-y-4">
        <ModeTabs mode={mode} onChange={withReset(setMode)} />
        {mode === "grid" ? (
          <GridSettings
            width={width}
            height={height}
            sizeValid={sizeValid}
            grid={grid}
            onWidthChange={withReset(setWidth)}
            onHeightChange={withReset(setHeight)}
          />
        ) : (
          <>
            <TemplateTabs template={template} onChange={withReset(setTemplate)} />
            <TemplateDetails template={template} />
          </>
        )}
      </section>

      <Button size="lg" onClick={handleConvert} disabled={!canConvert}>
        {converting && <Loader2 className="animate-spin" />}
        {converting ? "Конвертація…" : "Конвертувати"}
      </Button>

      {result && <ConvertSuccess result={result} />}
      {error && <ErrorAlert message={error} />}
    </main>
  );
}
