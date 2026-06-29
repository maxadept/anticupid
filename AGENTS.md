# Emoji

## Hard Rule
**All** characters with rune > 0x7F in the UI must render exclusively through `emojiFont` (NotoEmoji, opentype). No fallbacks to `fontFace`/`titleFont` (NotoSansJP, freetype).

## The Only Correct Way
`golang.org/x/image/font/opentype`:
```
opentypeFont, _ := opentype.Parse(fontData)
face, _ := opentype.NewFace(opentypeFont, &opentype.FaceOptions{Size: 20, DPI: 72})
```

## Where Fonts Are Loaded
- `game.go` — `NewGame()` — `g.emojiFont` (Size: 20)
- `menu.go` — `NewMenu()` — `m.emojiFont` (Size: 20)
- `menu.go` — `NewSettingsMenu()` — `s.emojiFont` (Size: 20), `s.titleEmojiFont` (Size: 42 for title)

## Verification: All Emojis Must Be Real
The symbol must be in NotoEmoji. A runtime check is added in `emoji.go`:
```go
func glyphExists(f font.Face, r rune) bool {
    _, ok := f.GlyphAdvance(r)
    return ok
}
```
`verifyEmojiGlyphs` is called during `NewGame()`, `NewMenu()`, `NewSettingsMenu()` — if a symbol is not found in the font, it writes to `emoji_error.log` and terminates the game via `log.Fatal`.

When adding a new emoji to the UI, add it to the corresponding `verifyEmojiGlyphs` call.

NotoEmoji does NOT contain:
- ✧ U+2727 (White Four Pointed Star) — was in the settings subtitle, removed.
- Regular text characters and dingbats without emoji presentation (U+2700–U+27BF not fully covered).

## Menu Item Drawing Algorithm
```go
if len(item.text) > 0 {
    r, size := utf8.DecodeRuneInString(item.text)
    if r > 0x7F && r != utf8.RuneError {
        emoji = item.text[:size]
        bodyText = item.text[size:]
        emojiWidth = text.BoundString(emojiFont, emoji).Dx()
    }
}
```

## Pitfalls
1. `ebitenutil.DebugPrintAt` is not designed for Unicode — use `text.Draw`.
2. `text.BoundString` measures width ONLY for the font that will render the string. Do not measure emoji via `fontFace` — width will be 0 or incorrect.
3. Titles need a separate `titleEmojiFont` with Size matching `titleFont`, otherwise emoji will be too small.

---

# Project Structure

## Overview
Tower Defense in Go with Ebiten v2. Theme — anti-love with broken hearts.

## Technologies
- **Language**: Go 1.26.4
- **Engine**: Ebiten v2 (2D, hardware accelerated)
- **Fonts**: NotoSansJP-Regular.ttf, NotoEmoji-Regular.ttf (Google Freetype)

## File Structure
```
anticupid/
├── game.go              # Main loop, Update/Draw, state machine
├── menu.go              # Main menu and settings with heart particles
├── states.go            # State constants (StateMenu, StatePlaying, etc.)
├── emoji.go             # Emoji verification in fonts
├── entities/
│   ├── enemy.go         # Enemies: waypoint movement, HP, rendering
│   ├── tower.go         # Towers: targeting, shooting, rendering
│   └── bullet.go        # Bullets: homing, collision
├── player/
│   └── player.go        # Player lives and money
├── wave/
│   └── wave.go          # Waves: spawn 1 enemy/sec, 20 enemies/wave
├── path/
│   └── path.go          # Waypoint path, collision for placement
└── fonts/
    ├── NotoEmoji-Regular.ttf
    ├── NotoSans-Regular.ttf
    └── NotoSansJP-Regular.ttf
```

## Rendering Architecture
Pure vector (Ebiten vector primitives):
- Background — solid color with gradients
- Path — thick lines (20px) via `vector.StrokeLine`
- Towers — `vector.DrawFilledRect` + `vector.StrokeCircle` (attack range)
- Enemies — `vector.DrawFilledCircle` + HP bar
- UI — `text.Draw` with emoji icons

**No tile system** — everything is drawn with vectors.

## Gameplay Loop (StatePlaying)
1. Spawn enemies from wave (1/sec)
2. Update enemies (waypoint movement)
3. Update towers (target acquisition, cooldown-based shooting)
4. Update bullets (movement to target, hit detection)
5. Handle input (tower placement with mouse)
6. Check win/loss
7. Cleanup inactive entities

## Path System
Fixed waypoint sequence: (0,100) → (200,100) → (200,400) → (600,400) → (600,200) → (800,200)
- Used for enemy movement
- `DistanceToPath()` — tower placement validation
- `IsOnPath(pos)` — collision check

## Entities
**Enemy**: radius 12px, 3 HP, 100 px/sec speed, $10 reward
**Tower**: 30×30px, range 120px, 1 damage, 30-frame cooldown (0.5s), cost $50
**Bullet**: radius 4px, 400 px/sec, homing

## Resolution
Fixed 800×600. Playable area: 800×540 (UI panel 60px at bottom).

---

# Responsive Layout (Adaptive UI)

## Unified Principle: Width-Based Scaling
All UI adaptation is built like CSS `width: 100%; aspect-ratio: N/M`:

```
scale = screenWidth / 800
```

Base resolution for calculations — **800×600** (default window size). All pixel sizes in code are sizes at scale=1.0. Actual screen size: `baseValue * scale`.

## Anchor Reference

| Screen | Containers | Anchor |
|---|---|---|
| **Menu / Settings** (menu.go) | Single container filling the whole screen | `contain` (min-scale, vertically centered). Base 1280×720. Different approach — legacy. |
| **Game Over** (game.go) | Single container filling width | Top-anchored. `Y = offsetY + baseY * scale`, where `offsetY = screenHeight - 600*scale` (may be negative). Fonts are recreated when scale changes. |
| **HUD** (ui/hud/) | Two containers | **Top**: `Y = baseY * scale`. **Bottom**: `Y = offsetY + baseY * scale`, where `offsetY = screenHeight - 600*scale`. |

## Font Scaling
Fonts are recreated when scale changes in `Layout()`:
```go
Size: 20 * scale
DPI:  72
```
- HUD: in `game.go Layout()` via `hud.SetFont` / `hud.SetEmojiFont`.
- Game Over: in `repositionGameOver()`.
- Menu / Settings: inside `reposition()` using its own contentScale.

## Internal Button Proportions
If a button scales (`btnSize = baseSize * scale`), then **all** internal sizes must scale proportionally:
- line thickness, spacing between lines — `baseValue * scale` (not fixed pixels!)
- icons inside buttons — `baseIconSize * scale`
- text-to-emoji gap — `baseGap * scale`

**Bad** (fixed pixels):
```go
lineThickness = float32(2.5)  // breaks at scale != 1
```
**Good**:
```go
lineThickness = float32(2.5 * h.contentScale)
```

## Key Files
- `ui/hud/hud.go` — `computeLayout()`, `initButtonBounds()`
- `ui/hud/draw.go` — `drawMenuButton()`, `drawTowerButtonMinimal()`, `drawStatCompact()`, `drawTopElements()`, `drawBottomElements()`
- `game.go` — `Layout()` (HUD font scaling), `repositionGameOver()`, `drawGameOver()`
- `menu.go` — `reposition()` (Menu, Settings)

## UI Change Checklist
1. All size/offset/thickness/spacing inside a scaled component must multiply by `contentScale`.
2. Fonts must be recreated with `Size: baseSize * scale`.
3. When adding a new container — choose an anchor (top/bottom) and use `offsetY + baseY * scale`.
