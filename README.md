# Price Tag Converter

A simple price tag converter built to simplify and speed up working with price tags.

I originally developed this tool for personal use to solve a problem at work: the existing price tag generator lacked the templates I needed. This utility allows me to adapt price tags to specific formats and makes the workflow faster and easier.

It is also used by my colleagues.

## Tech Stack

- **Go** — application backend
- **React** — user interface
- **Wails 3** — desktop application framework

## How it works

The input is a PDF with one price tag per page or, for the 2 × 5 template, an `.xlsx` spreadsheet. The result is an A4 PDF saved next to it as `<name>_converted.pdf`; existing files are never overwritten.

- **Auto grid** — set the tag size, and the app fits as many tags as possible on a sheet and draws cut lines.
- **Template 3 × 7** — a fixed sheet with 63.5 × 38.1 mm labels, without cut lines.
- **Template 2 × 5** — a fixed sheet with 96 × 56 mm labels, without cut lines. Every non-empty cell in column A of the first worksheet becomes a label; bold text is kept, and the font size is chosen to fit. If some labels cannot be printed, the app lists their rows and saves nothing.

Print templates at 100% scale (Actual size), not "Fit to page".

The labels use the Noto Sans and M PLUS 1p fonts, licensed under the [SIL Open Font License](./internal/labels/fonts/OFL.txt) ([M PLUS 1p](./internal/labels/fonts/OFL-MPLUS1p.txt)).


## Screenshots

![Main Window](./screenshots/main-window.png)
