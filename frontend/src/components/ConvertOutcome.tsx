import { CircleAlert, CircleCheck } from "lucide-react";

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import type { ConvertResult } from "@/lib/bindings";

export function ConvertSuccess({ result }: { result: ConvertResult }) {
  return (
    <Alert>
      <CircleCheck />
      <AlertTitle>Готово</AlertTitle>
      <AlertDescription>
        <p>
          Цінників: {result.tags}, аркушів: {result.outputPages}, на аркуші: до{" "}
          {result.perSheet}
        </p>
        <p className="break-all">Збережено: {result.outputPath}</p>
      </AlertDescription>
    </Alert>
  );
}

export function ErrorAlert({ message }: { message: string }) {
  return (
    <Alert variant="destructive">
      <CircleAlert />
      <AlertTitle>Помилка</AlertTitle>
      <AlertDescription className="max-h-48 overflow-y-auto wrap-anywhere whitespace-pre-line">
        {message}
      </AlertDescription>
    </Alert>
  );
}
