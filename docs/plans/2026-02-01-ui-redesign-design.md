# LiteGate UI Redesign - Design Document

**Date:** 2026-02-01
**Status:** Approved
**Aesthetic:** Developer-centric dark mode (Linear/Vercel inspired)

## Overview

Comprehensive UI redesign focusing on:
- Visual refresh with dark theme
- UX improvements (drag-and-drop rules, explicit save pattern)
- Consistency cleanup (unified components)
- Modernization (motion, micro-interactions)

## Design System Foundation

### Color Palette - "Midnight Engineer"

```css
:root {
  /* Backgrounds */
  --bg-primary: #0a0a0b;
  --bg-secondary: #141417;
  --bg-tertiary: #1c1c21;

  /* Borders */
  --border-subtle: #27272a;
  --border-focus: #3b82f6;

  /* Text */
  --text-primary: #fafafa;
  --text-secondary: #a1a1aa;
  --text-muted: #52525b;

  /* Accents */
  --accent-blue: #3b82f6;
  --accent-green: #22c55e;
  --accent-amber: #f59e0b;
  --accent-red: #ef4444;
}
```

### Typography

| Usage | Font | Weight | Size |
|-------|------|--------|------|
| Display/Headings | JetBrains Mono | 600 | 24-32px |
| Body | IBM Plex Sans | 400 | 14px |
| Labels | IBM Plex Sans | 500 | 12px |
| Code/Keys | JetBrains Mono | 400 | 13px |

### Spacing & Radius

- Base unit: 4px
- Border radius: 4px (inputs), 6px (cards)
- Borders: 1px throughout, no heavy shadows

---

## Layout Architecture

### Shell Structure

```
┌─────────────────────────────────────────────────────────────────────────┐
│ ┌──────────┐ ┌─────────────────────────────────────┐ ┌────────────────┐ │
│ │  NAV     │ │         MAIN CONTENT                │ │   CHANGELOG    │ │
│ │  RAIL    │ │                                     │ │   SIDEBAR      │ │
│ │  56px    │ │         flex-1                      │ │   320px        │ │
│ │  fixed   │ │                                     │ │   collapsible  │ │
│ └──────────┘ └─────────────────────────────────────┘ └────────────────┘ │
└─────────────────────────────────────────────────────────────────────────┘
```

### Navigation Rail (Left - 56px)

- Icon-only, tooltip on hover
- 20px stroke icons
- Active state: left border accent + bg highlight
- Project/Environment selector at top
- User avatar at bottom

### Changelog Sidebar (Right - 320px)

- Hidden when no pending changes
- Slides in from right when changes exist
- Shows diff per change with individual revert
- Apply All / Discard All actions
- Keyboard shortcut: Cmd+Shift+S

### Top Bar

- Minimal breadcrumb only
- Global search (Cmd+K) as icon

---

## Flag Rules - Core Experience

### Drag-and-Drop Rules List

```
┌─────────────────────────────────────────────────────────────────┐
│  ⋮⋮  Priority 1                                        ≡  ···  │
│      ─────────────────────────────────────────────────────────  │
│      IF user.plan == "enterprise" AND user.country IN [...]    │
│      THEN → Variation: enabled (100%)                          │
└─────────────────────────────────────────────────────────────────┘
```

- Drag handle (⋮⋮) on left, visible on hover
- Priority badge updates live during drag
- Syntax-highlighted rule expression
- Collapse/expand for details
- Actions menu (Edit, Duplicate, Delete)

### Visual States

| State | Appearance |
|-------|------------|
| Default | bg-secondary, subtle border |
| Hover | Lighter bg, drag handle visible |
| Dragging | Elevated shadow, scale(1.02) |
| Drop target | Blue dashed border |
| Pending change | Amber left border + dot |
| New (unsaved) | Green left border + "NEW" badge |
| Deleted (pending) | Red left border, strikethrough |

### Inline Editing

- Click to edit inline (no modal for simple changes)
- Tab through fields
- Escape to cancel, Enter to confirm
- Complex rules open slide-over panel

---

## Changelog Sidebar - Pending Changes

### Structure

```
┌──────────────────────────────────┐
│  ◉ 3 pending changes             │
│  ─────────────────────────────── │
│  [Apply All]  [Discard All]      │
├──────────────────────────────────┤
│  ┌────────────────────────────┐  │
│  │ ↕ REORDERED                │  │
│  │ Rule: Beta Users           │  │
│  │ Priority: 2 → 1            │  │
│  │                   [Revert] │  │
│  └────────────────────────────┘  │
│  ┌────────────────────────────┐  │
│  │ ✎ MODIFIED                 │  │
│  │ Rule: Premium Users        │  │
│  │ - user.plan == "pro"       │  │
│  │ + user.plan == "premium"   │  │
│  │                   [Revert] │  │
│  └────────────────────────────┘  │
└──────────────────────────────────┘
```

### Change Types

| Type | Badge Color | Icon |
|------|-------------|------|
| Added | Green | + |
| Modified | Amber | ✎ |
| Removed | Red | − |
| Reordered | Blue | ↕ |

### Behavior

- Click change to scroll to item in main content
- Revert animates item back to original
- Apply All: brief toast confirmation
- Discard All: keyboard-friendly confirm dialog
- Empty state: sidebar auto-hides
- Persists in localStorage, warns on browser close

---

## Component Library

### Buttons

| Variant | Style |
|---------|-------|
| Primary | bg-accent-blue, white text |
| Secondary | transparent, border-subtle |
| Ghost | transparent, no border |
| Danger | bg-accent-red, white text |

All: height 32px, font-size 13px, font-weight 500

### Inputs

- Height: 36px
- Background: bg-tertiary
- Border: 1px border-subtle, focus:border-focus
- Labels: 12px, above input, text-secondary

### Modals

- All use Headless UI Dialog
- Backdrop: bg-black/80 with blur
- Panel: bg-secondary, max-width 480px, radius 6px
- Slide-over for complex forms

### Empty States

- Centered monochrome icon (24px)
- Title + description + single CTA
- Consistent across all views

### Loading States

- Skeleton loaders (not spinners)
- Subtle pulse animation
- Full-page: centered logo pulse

---

## Page Updates

### Dashboard
- Dark cards, subtle borders
- Large monospace stat numbers
- Compact recent flags list

### Flags List
- Table: Toggle | Key | Name | Type | Updated
- Inline toggle per row
- Batch select for bulk operations

### Flag Detail
- Tabs: Overview | Rules | Rollout | Activity | Scheduling
- Rules: drag-and-drop with changelog
- Rollout: large slider with hash preview

### Segments
- Similar list pattern to flags
- Inline member count
- CEL expression in monospace

### Insights
- Dark charts with accent colors
- Sparklines in stat cards
- Horizontal bar for flag usage

### Settings
- Grouped sections
- Inline environment color picker
- Masked SDK keys with copy

---

## Motion & Interactions

### Drag and Drop
- Pickup: scale(1.02), shadow, 150ms
- Drop: bounce settle, 200ms spring
- Reorder: siblings slide 150ms
- Library: @dnd-kit/core

### Changelog Sidebar
- Enter: slide right, 250ms
- Exit: slide right, 200ms
- Cards: stagger 50ms delay

### General
- Page transitions: fade + slide, 150ms
- Modals: backdrop fade + panel slide, 200ms
- Hover: 100ms
- Focus rings: 150ms fade

### Feedback
- Toasts: slide from bottom-right, 4s dismiss
- Success: brief green flash
- Errors: shake animation, 200ms

---

## Implementation Notes

### Dependencies to Add
- `@dnd-kit/core` - drag and drop
- `@dnd-kit/sortable` - sortable lists
- `framer-motion` or keep CSS for animations
- JetBrains Mono font
- IBM Plex Sans font

### Files to Create/Modify

**New Files:**
- `ui/src/styles/tokens.css` - CSS variables
- `ui/src/components/ui/Skeleton.tsx` - loading states
- `ui/src/components/ChangelogSidebar.tsx` - pending changes
- `ui/src/components/DraggableRuleList.tsx` - rules with DnD
- `ui/src/hooks/usePendingChanges.ts` - change tracking
- `ui/src/components/NavRail.tsx` - collapsed nav

**Major Refactors:**
- `ui/src/components/Layout.tsx` - new shell structure
- `ui/src/pages/FlagDetail.tsx` - tabs + rules DnD
- `ui/src/components/ui/Button.tsx` - new variants
- `ui/src/components/ui/Input.tsx` - dark styling
- `ui/src/index.css` - dark theme base

### Migration Strategy

1. Implement design tokens first (colors, typography)
2. Update base components (Button, Input, Card)
3. Build new Layout shell with NavRail
4. Add ChangelogSidebar + usePendingChanges hook
5. Refactor FlagDetail with drag-and-drop rules
6. Update remaining pages one by one
7. Polish animations and micro-interactions
