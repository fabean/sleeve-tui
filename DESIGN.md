---
name: Sleeve TUI
description: A restrained terminal record library for listening to complete albums.
---

## Overview

Artists and albums are the primary destinations. Artist discographies use release order. Queue and current-track details support album listening without dominating browsing.

## Colors

Use the terminal foreground and background. ANSI palette cyan is the accent for active navigation, table headings, and playback state. Reverse video identifies the selected row. Omarchy supplies the actual palette through the terminal; respect NO_COLOR. Never embed fixed RGB colors.

## Typography

Inherit the terminal font and size. Bold marks screen titles and selected context. Right-align counts and durations; calculate width in terminal cells, including wide Unicode metadata.

## Layout

Two-cell outer padding. Cap the working canvas at 140 columns and center it in larger terminals. Below 110 columns omit the context panel. The table expands into that space. Preserve a fixed player strip and context-specific keyboard hints at the bottom. Render only visible records. Minimum supported size is 45 columns by 16 rows.

## Components

Navigation, title, subtitle, table, status, and player form one consistent vertical structure. Artist tables show aligned album counts. Album tables show release date before title, and artist where space permits. Track and queue tables show aligned durations. A full-row selection remains visible without relying on color. Wide layouts show selected metadata, actions, and up to three upcoming tracks. Search occupies the status line. Settings mask the password. Help scrolls in small terminals.

## Do's and Don'ts

Keep artist and album playback actions visible. Sanitize untrusted terminal metadata. Reuse the same spacing and width helpers. Do not fetch artwork, add decorative animation, or create unbounded caches. Preserve the low-memory audio process lifecycle.
