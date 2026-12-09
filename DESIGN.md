---
name: Sleeve TUI
description: A restrained terminal record library for listening to complete albums.
---

## Overview

Artists and albums are the primary destinations. Artist discographies use release order. Queue and current-track details support album listening without dominating browsing.

## Colors

Default uses the terminal foreground and background. Resolve Omarchy’s accent and selection to the terminal’s ANSI slots. Use a directional marker on the selected row. Group low, middle and high frequencies by color, and encode their levels with glyph height or density. Omarchy supplies the actual palette through the terminal; respect NO_COLOR. Hacker paints a local dark canvas with phosphor green text, sea-green traces and amber peaks. Theme changes apply to the library, meters and all eight visualizers. Keep the terminal’s own palette intact.

## Typography

Inherit the terminal font and size. Bold marks screen titles and selected context. Right-align counts and durations; calculate width in terminal cells, including wide Unicode metadata.

## Layout

Two-cell outer padding. Cap the library and player at 152 columns and center them in larger terminals. Focus mode gives the plot the full terminal width. Below 110 columns omit the context panel. The table expands into that space. Preserve a fixed player strip and context-specific keyboard hints at the bottom. Render only visible records. At 38 columns by 12 rows, keep the navigation, current selection and essential keys visible. Hide the empty player strip until the queue contains a track.

## Navigation motion

Default stays still while browsing. The Hacker opening uses a center-out CRT aperture on a fixed canvas. A small amber sleeve and a teal trace give the index a slow pulse. Opening an artist or album resolves its visible titles in place from the top down. Selection, dates and durations stay legible. The next navigation key completes the reveal and performs its regular action. Pause the decorative clock in the player, editors, help and settled album tracklists. The appearance picker includes a switch for these effects.

## Components

Navigation, title, subtitle, table, status, and player form one consistent vertical structure. Artist tables show initials and aligned album counts. The wide sidebar shows how the collection is distributed by initial. Album tables show release date before title, and artist where space permits. Track and queue tables show aligned durations. A track-length profile shows the shape of an album and marks the selected song. A full-row selection remains visible without relying on color. Wide layouts show selected metadata, actions, and up to three upcoming tracks. Search opens under the heading. The player pairs track metadata with an audio-driven stage. Wide players include a clickable scene list. Compact players expose the list on demand. The five geometric scenes share a two-by-four-dot Braille surface. The three meters use bars and density glyphs. A wide library puts a smaller analyzer above upcoming tracks. In compact terminals it sits beside the transport. Settings mask the password. Help scrolls in small terminals.

## Album art

Draw each cover at its original aspect ratio, accounting for the shape of a terminal cell. Show the cover for the selected album or queue row, and the current track in the player. Keep the audio plot visible beside the player thumbnail. Default reproduces the sleeve colors with half-blocks. Hacker uses dithered phosphor dots. Plain ASCII expresses brightness through character density. The enlarged view reserves its center for the artwork and keeps the album, artist and return key visible.

## Implementation

Keep artist and album playback actions visible. Sanitize untrusted terminal metadata. Reuse the same spacing and width helpers. Fetch a thumbnail only when it can be displayed, cancel superseded requests and cap the in-memory cache at six covers per connection. Reuse the rendered cells while the audio plot advances. Preserve the low-memory audio process lifecycle.
