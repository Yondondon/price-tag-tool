# Price Tag Converter

A simple price tag converter built to simplify and speed up working with price tags.

I originally developed this tool for personal use to solve a problem at work: the existing price tag generator lacked the templates I needed. This utility allows me to adapt price tags to specific formats and makes the workflow faster and easier.

It is also used by my colleagues.

## Tech Stack

- **Go** — application backend
- **React** — user interface
- **Wails 3** — desktop application framework

## How it works

The input is a PDF with one price tag per page. The result is an A4 PDF saved next to it as `<name>_converted.pdf`; existing files are never overwritten.

- **Auto grid** — set the tag size, and the app fits as many tags as possible on a sheet and draws cut lines.
- **Template** — a fixed 3 × 7 sheet with 63.5 × 38.1 mm labels, without cut lines.


## Screenshots

![Main Window](./screenshots/main-window.png)
