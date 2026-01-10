# dots - Implementation Plan

## Overview

Terminal markdown editor with **inline block editing**. The key innovation: document renders as beautiful markdown, but clicking/entering a block switches just that block to raw editing mode.

## Core Concept: Block-Based Editing

```
Document renders like this:        When you focus a block:

┌────────────────────────┐        ┌────────────────────────┐
│ # My Document          │        │ # My Document          │
│                        │        │                        │
│ A rendered paragraph   │   →    │ A rendered paragraph   │
│ with nice formatting.  │        │ with nice formatting.  │
│                        │        │                        │
│ Another paragraph      │        │ ┌──────────────────┐   │
│ here.                  │        │ │Another paragraph_│   │ ← raw textarea
│                        │        │ └──────────────────┘   │
│ • list item            │        │ • list item            │
└────────────────────────┘        └────────────────────────┘
```

## Phase 1: Foundation

### 1.1 Project Setup
- [ ] Go module, deps (bubbletea, glamour, bubbles, lipgloss, goldmark)
- [ ] main.go: parse CLI arg for folder path
- [ ] Basic Bubble Tea scaffold
- [ ] Makefile (dev, build)

### 1.2 Block Parser
- [ ] Use goldmark to parse markdown → AST
- [ ] Extract blocks with source line ranges
- [ ] Block types: heading, paragraph, list, code, blockquote, hr
- [ ] Rebuild source from blocks

### 1.3 Editor Component
- [ ] Model: source string, []Block, focusedBlockIndex
- [ ] View: render each block
  - unfocused: Glamour rendered
  - focused: raw textarea
- [ ] Navigate blocks: up/down arrows
- [ ] Enter block: Enter or start typing
- [ ] Exit block: Escape
- [ ] Update source when block content changes

### 1.4 File Tree
- [ ] Walk directory, filter .md
- [ ] Render as indented list (no fancy tree lib needed initially)
- [ ] j/k or arrow navigation
- [ ] Enter to open file → load into editor
- [ ] Show current selection

### 1.5 Layout & Navigation
- [ ] Two pane: tree (fixed width ~25) | editor (flex)
- [ ] Tab or Ctrl+h/l to switch focus between panes
- [ ] Status bar: current file, modified indicator

### 1.6 File Operations
- [ ] Load file into editor
- [ ] Save: Ctrl+S
- [ ] Track modified state (compare to disk)
- [ ] New file: Ctrl+N (prompt for name)

---

## Phase 2: Polish

- [ ] Smooth scroll in editor
- [ ] Syntax highlighting in raw textarea
- [ ] Fuzzy file finder (Ctrl+P)
- [ ] Create new folder
- [ ] Delete file (with confirm)
- [ ] Undo/redo per block

## Phase 3: Obsidian Features (later)

- [ ] [[wiki-links]]
- [ ] Backlinks
- [ ] Tags
- [ ] Daily notes

---

## Technical Details

### Block Parsing Strategy

Use goldmark AST walker:
```go
type Block struct {
    Type      string  // "heading", "paragraph", etc
    Source    string  // raw markdown for this block
    StartLine int
    EndLine   int
}
```

Parse on load, reparse on save/blur of edited block.

### Rendering Mixed Content

In View():
```
for i, block := range blocks {
    if i == focusedIndex {
        // render textarea with block.Source
    } else {
        // glamour.Render(block.Source)
    }
}
```

### Cursor Navigation

- Arrow keys move between blocks when not editing
- Enter/type enters edit mode on current block
- Escape exits edit mode
- Arrow up at top of textarea → exit and move to prev block
- Arrow down at bottom → exit and move to next block

---

## Open Questions (resolved)

1. ~~Editor UX~~ → Inline block editing (option C)
2. ~~Vim keys~~ → No, standard
3. ~~Name~~ → dots
4. ~~Obsidian~~ → Later
5. ~~Folder~~ → CLI arg

## Remaining Questions

None for now. Ready to implement.
