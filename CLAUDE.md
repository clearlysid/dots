# dots

Terminal markdown editor with inline block editing. Charm.sh stack.

## Tech Stack

- **Go** - Charm ecosystem native
- **Bubble Tea** - TUI framework (Elm architecture)
- **Glamour** - Markdown rendering
- **Bubbles** - UI components (textarea, viewport)
- **Lip Gloss** - Styling
- **goldmark** - Markdown parsing (for block detection)

## Architecture

```
┌─────────────┬──────────────────────────────────┐
│ File Tree   │  Content (inline editing)        │
│             │                                  │
│ folder/     │  # Heading          ← rendered   │
│ ├─ note.md  │  Some paragraph     ← rendered   │
│ └─ sub/     │  |editing here|     ← raw input  │
│             │  - list item        ← rendered   │
└─────────────┴──────────────────────────────────┘
```

## Inline Editing Model

Document = list of Blocks. Each block:
- Has source range (line start, line end)
- Rendered by Glamour when not focused
- Becomes textarea when focused
- Blur → re-render, update source

## Commands

- `go run .` or `make dev` - Run
- `make build` - Build binary
- Usage: `dots <folder>`

## Code Layout

```
cmd/dots/main.go        - Entry point
internal/
  app/                  - Main Bubble Tea app
  tree/                 - File tree component
  editor/               - Block-based editor
  block/                - Block parsing/tracking
```

## Conventions

- Elm architecture: Model → Update → View
- Components are self-contained Bubble Tea models
- Minimal abstraction
