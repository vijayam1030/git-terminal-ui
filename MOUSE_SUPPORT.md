# Mouse Support Implementation

## Overview
Mouse support has been added to the CLI mode (Bubble Tea TUI), making git-ue interactive like magit. You can now click with your mouse to navigate and perform actions!

## Features Implemented

### 1. **Mouse Support Enabled**
- Added `tea.WithMouseCellMotion()` to the Bubble Tea program initialization in `main.go`
- This enables full mouse tracking including clicks, movement, and scroll wheel

### 2. **Clickable View Tabs**
- Click on `[1] Status`, `[2] Log`, or `[3] Branches` in the header to switch between views
- Active tab is highlighted with a different style
- The tabs are now visually styled as buttons

### 3. **Interactive File Lists (Status View)**
- **Click on any unstaged file** → Immediately stages it
- **Click on any staged file** → Immediately unstages it
- Hover hints show "(click to stage)" and "(click to unstage)" on section headers

### 4. **Interactive Branch List**
- **Click on any branch** → Immediately checks out that branch
- Section header shows "(click to checkout)" hint
- Current branch is marked with `*` and highlighted

### 5. **Interactive Commit Log**
- **Click on any commit** → Selects that commit
- Mouse wheel scroll support for navigating through commits

### 6. **Mouse Wheel Scrolling**
- Scroll up/down with mouse wheel to navigate through lists
- Works in all views (status, log, branches)

### 7. **Action Buttons in Footer**
- Visual button indicators show available actions:
  - `[S] Stage All` - visible when unstaged files exist
  - `[U] Unstage All` - visible when staged files exist
  - `[c] Commit` - visible when staged files exist
  - `[r] Refresh` - always visible
- These can still be triggered with keyboard shortcuts

### 8. **Visual Feedback**
- Mouse support indicator: "🖱️ mouse-enabled" in footer help text
- Selected items highlighted in bold purple/pink color
- Cursor indicator `>` shows keyboard cursor position
- Styled tabs and buttons with background colors

## Usage

### CLI Mode (Default)
```bash
# Run in CLI mode with mouse support
./git-ue

# Or explicitly
./git-ue --cli
```

### GUI Mode (Fyne - already had mouse support)
```bash
./git-ue --gui
```

## Mouse Actions Summary

| Location | Click Action | Alternative Keyboard |
|----------|--------------|---------------------|
| Unstaged file | Stage file | `Enter` or `Space` |
| Staged file | Unstage file | `Enter` or `Space` |
| Branch name | Checkout branch | `Enter` |
| Commit entry | Select commit | `↑` / `↓` or `k` / `j` |
| View tab | Switch view | `1`, `2`, `3` |
| Anywhere | Scroll wheel | `↑` / `↓` or `k` / `j` |

## Implementation Details

### Files Modified
1. **main.go** - Added `tea.WithMouseCellMotion()` to program initialization
2. **model.go** - Major enhancements:
   - Added mouse coordinate tracking fields
   - Added `tea.MouseMsg` handler in `Update()`
   - Implemented `handleMouseClick()` function
   - Implemented view-specific click handlers:
     - `handleStatusViewClick()`
     - `handleLogViewClick()`
     - `handleBranchViewClick()`
   - Enhanced rendering with styled tabs and buttons
   - Added visual hints for clickable areas

### Technical Approach
- Mouse events are processed in the `Update()` function
- Click coordinates are mapped to content areas
- Each view calculates its own line offsets to determine what was clicked
- Direct actions (stage/unstage/checkout) happen immediately on click
- This mimics magit's behavior where clicking performs the action

## Future Enhancements
Possible improvements:
- [ ] Right-click context menus
- [ ] Drag-and-drop for files
- [ ] Double-click vs single-click differentiation
- [ ] Hover highlighting before click
- [ ] Mouse-based diff navigation
- [ ] Clickable commit hashes to show details

## Compatibility
- Works on Windows, macOS, and Linux terminals that support mouse events
- Most modern terminals support mouse tracking (Windows Terminal, iTerm2, GNOME Terminal, etc.)
- For best experience, use a terminal with full mouse support
