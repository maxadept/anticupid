package hud

import (
	"image"
	"image/color"
	"strings"
	"unicode/utf8"

	"anticupid/entities"
	"anticupid/grid"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
)

var (
	textPrimary   = color.RGBA{240, 235, 245, 255}
	textSecondary = color.RGBA{180, 170, 195, 200}
	heartColor    = color.RGBA{255, 60, 80, 255}
	coinColor     = color.RGBA{255, 200, 80, 255}
	waveColor     = color.RGBA{150, 170, 210, 255}
	starColor     = color.RGBA{255, 215, 0, 255}
	starEmptyColor = color.RGBA{80, 70, 60, 200}

	btnBgNormal   = color.RGBA{40, 35, 50, 180}
	btnBgHover    = color.RGBA{60, 50, 75, 200}
	btnBgActive   = color.RGBA{100, 60, 80, 220}
	btnBgDisabled = color.RGBA{30, 25, 35, 100}
	btnBorder     = color.RGBA{255, 100, 130, 120}
)

var fontFace font.Face
var emojiFont font.Face
var cardFontFace font.Face
var cardEmojiFont font.Face
var frameCount float64

func SetFont(f font.Face) {
	fontFace = f
}

func SetEmojiFont(f font.Face) {
	emojiFont = f
}

func SetCardFont(f font.Face) {
	cardFontFace = f
}

func SetCardEmojiFont(f font.Face) {
	cardEmojiFont = f
}

func SetFrameCount(fc float64) {
	frameCount = fc
}

func (h *HUD) Draw(screen *ebiten.Image) {
	frameCount++
	h.refreshExitBounds()
	h.drawTopElements(screen)
	h.drawBottomTowerPanel(screen)
	if h.TowerInfoOpen {
		h.drawTowerInfoPanel(screen)
	}
	if h.showRoadTooltip {
		h.drawRoadTooltip(screen)
	}
	if h.showEnemyTooltip {
		h.drawEnemyTooltip(screen)
	}
}

func (h *HUD) refreshExitBounds() {
	sc := h.contentScale
	btnSize := int(menuButtonSize * sc)
	baseX := int((baseWidth - menuButtonSize - 20) * sc)
	topY := int(topPadding * sc)

	spSize := int(speedButtonSize * sc)
	spGap := int(6 * sc)
	hmGap := int(8 * sc)

	sp2X := baseX - spSize - hmGap
	sp1X := sp2X - spSize - spGap
	sp0X := sp1X - spSize - spGap

	if emojiFont != nil {
		pauseBounds := text.BoundString(emojiFont, "⏸")
		h.SpeedButtonBounds[0] = image.Rect(
			sp0X, topY+pauseBounds.Min.Y,
			sp0X+spSize, topY+pauseBounds.Max.Y,
		)
		playBounds := text.BoundString(emojiFont, "▶")
		h.SpeedButtonBounds[1] = image.Rect(
			sp1X, topY+playBounds.Min.Y,
			sp1X+spSize, topY+playBounds.Max.Y,
		)
		ffBounds := text.BoundString(emojiFont, "⏩")
		h.SpeedButtonBounds[2] = image.Rect(
			sp2X, topY+ffBounds.Min.Y,
			sp2X+spSize, topY+ffBounds.Max.Y,
		)
		exitBounds := text.BoundString(emojiFont, "❎")
		h.ExitButtonBounds = image.Rect(
			baseX, topY+exitBounds.Min.Y,
			baseX+btnSize, topY+exitBounds.Max.Y,
		)
	} else {
		h.SpeedButtonBounds[0] = image.Rect(sp0X, topY, sp0X+spSize, topY+spSize)
		h.SpeedButtonBounds[1] = image.Rect(sp1X, topY, sp1X+spSize, topY+spSize)
		h.SpeedButtonBounds[2] = image.Rect(sp2X, topY, sp2X+spSize, topY+spSize)
		h.ExitButtonBounds = image.Rect(baseX, topY, baseX+btnSize, topY+btnSize)
	}
}

func (h *HUD) drawTopElements(screen *ebiten.Image) {
	sc := h.contentScale
	baseY := topPadding

	sx := int(20 * sc)
	sy := int(baseY * sc)
	if emojiFont != nil {
		text.Draw(screen, "❤️", emojiFont, sx, sy, heartColor)
	}
	if fontFace != nil {
		gap := int(24 * h.contentScale)
		heartStr := itoa(h.player.Hearts()) + "/" + itoa(h.maxCouples)
		text.Draw(screen, heartStr, fontFace, sx+gap, sy, textPrimary)
	}

	sx = int(140 * sc)
	h.drawStatCompact(screen, "💰", h.player.Money(), sx, sy, coinColor)

	sx = int(280 * sc)
	levelText := "📊 Lv" + itoa(h.currentLevel)
	if fontFace != nil && emojiFont != nil {
		h.drawEmojiText(screen, levelText, sx, sy, waveColor)
	}

	sx = int(400 * sc)
	if emojiFont != nil {
		emojiBounds := text.BoundString(emojiFont, "🌊")
		text.Draw(screen, "🌊", emojiFont, sx, sy, waveColor)
		if h.wave != nil {
			waveInfo := " " + itoa(h.wave.Number())
			if fontFace != nil {
				text.Draw(screen, waveInfo, fontFace, sx+emojiBounds.Dx(), sy, textPrimary)
			}
		}
	}

	spBtnSize := int(speedButtonSize * sc)
	spGap := int(6 * sc)
	hmGap := int(8 * sc)
	btnX := int((baseWidth - menuButtonSize - 20) * sc)

	sp2X := btnX - spBtnSize - hmGap
	sp1X := sp2X - spBtnSize - spGap
	sp0X := sp1X - spBtnSize - spGap
	h.drawSpeedButton(screen, sp0X, sy, spBtnSize, "⏸", h.speedButtonHovered[0], h.SpeedMultiplier == 0)
	h.drawSpeedButton(screen, sp1X, sy, spBtnSize, "▶", h.speedButtonHovered[1], h.SpeedMultiplier == 1.0)
	h.drawSpeedButton(screen, sp2X, sy, spBtnSize, "⏩", h.speedButtonHovered[2], h.SpeedMultiplier == 4.0)
	h.drawMenuButton(screen, sy)
}

func (h *HUD) drawBottomTowerPanel(screen *ebiten.Image) {
	towers := h.availableTowerTypes()
	for i, tt := range towers {
		r := h.TowerButtonBounds[i]
		stats := entities.TowerStatTable[tt]
		canAfford := h.player.CanAfford(stats.Cost)
		selected := h.SelectedTowerType == tt && h.PlacementMode
		hovered := h.towerButtonHovered[i]
		h.drawTowerButtonCompact(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), tt, stats, selected, hovered, canAfford)
	}
	if h.showTooltip {
		h.drawTowerInfoCard(screen, h.tooltipTower)
	}
}

func (h *HUD) drawTowerButtonCompact(screen *ebiten.Image, x, y, size float32, tt entities.TowerType, stats entities.TowerStats, selected, hovered, affordable bool) {
	sc := h.contentScale
	borderW := float32(1.5 * sc)
	if borderW < 1 {
		borderW = 1
	}

	var bgColor, borderColor color.RGBA
	switch {
	case !affordable:
		bgColor = color.RGBA{30, 25, 35, 100}
		borderColor = color.RGBA{80, 60, 75, 60}
	case selected:
		bgColor = color.RGBA{100, 30, 55, 200}
		borderColor = color.RGBA{255, 77, 121, 220}
	case hovered:
		bgColor = color.RGBA{40, 22, 48, 180}
		borderColor = color.RGBA{255, 110, 160, 200}
	default:
		bgColor = color.RGBA{24, 16, 34, 140}
		borderColor = color.RGBA{100, 50, 80, 140}
	}

	vector.DrawFilledRect(screen, x, y, size, size, bgColor, false)
	vector.StrokeRect(screen, x, y, size, size, borderW, borderColor, false)

	// Top accent line
	catBody, _ := entities.CategoryColors(stats.Category)
	catBody.A = 200
	if !affordable {
		catBody.A = 60
	}
	lineH := float32(2.5 * sc)
	vector.DrawFilledRect(screen, x, y, size, lineH, catBody, false)

	// Emoji
	if emojiFont != nil && stats.Emoji != "" {
		bounds := text.BoundString(emojiFont, stats.Emoji)
		cx := int(x + size/2)
		cy := int(y + size/2)
		clr := textPrimary
		if !affordable {
			clr = color.RGBA{150, 130, 120, 180}
		}
		text.Draw(screen, stats.Emoji, emojiFont, cx-bounds.Dx()/2, cy+bounds.Dy()/2, clr)
	}
}

func (h *HUD) drawTowerInfoCard(screen *ebiten.Image, tt entities.TowerType) {
	sc := h.contentScale
	stats := entities.TowerStatTable[tt]

	panelW := int(infoPanelWidth * sc)
	padding := int(8 * sc)
	lineH := int(13 * sc)

	rightEdge := int(float64(h.screenWidth) - bottomPanelMargin*sc)
	leftEdge := rightEdge - panelW
	bottomEdge := int(float64(h.screenHeight) - bottomPanelMargin*sc)

	desc := stats.Description
	descLines := splitLines(desc)

	hasElement := stats.Element != ""
	titleH := int(17 * sc)
	elemH := int(12 * sc)
	contentH := titleH + padding + len(descLines)*lineH + padding
	if hasElement {
		contentH += elemH + int(3*sc)
	}
	contentH += int(13 * sc)
	cardH := contentH + padding*2
	topEdge := bottomEdge - cardH

	vector.DrawFilledRect(screen, float32(leftEdge), float32(topEdge), float32(panelW), float32(cardH),
		color.RGBA{15, 10, 22, 240}, false)

	vector.StrokeRect(screen, float32(leftEdge), float32(topEdge), float32(panelW), float32(cardH),
		float32(1.5*sc), color.RGBA{255, 77, 121, 150}, false)

	curY := topEdge + padding

	if cardEmojiFont != nil && stats.Emoji != "" {
		eb := text.BoundString(cardEmojiFont, stats.Emoji)
		text.Draw(screen, stats.Emoji, cardEmojiFont, leftEdge+padding, curY+eb.Dy(), textPrimary)
	}
	if cardFontFace != nil {
		nameX := leftEdge + padding
		if cardEmojiFont != nil && stats.Emoji != "" {
			nameX += int(22 * sc)
		}
		text.Draw(screen, stats.Name, cardFontFace, nameX, curY+int(11*sc), textPrimary)
	}
	curY += titleH

	if cardFontFace != nil {
		for _, line := range descLines {
			text.Draw(screen, line, cardFontFace, leftEdge+padding, curY+int(10*sc), textSecondary)
			curY += lineH
		}
	}
	curY += padding

	if hasElement && cardFontFace != nil {
		catBody, _ := entities.CategoryColors(stats.Category)
		elemText := stats.Element
		text.Draw(screen, elemText, cardFontFace, leftEdge+padding, curY+int(10*sc), catBody)
		curY += elemH + int(3*sc)
	}

	if cardFontFace != nil {
		cx := leftEdge + padding
		cy := curY + int(10*sc)
		if cardEmojiFont != nil {
			emojiBounds := text.BoundString(cardEmojiFont, "💰")
			text.Draw(screen, "💰", cardEmojiFont, cx, cy, coinColor)
			cx += emojiBounds.Dx()
		}
		costVal := "$" + itoa(stats.Cost)
		text.Draw(screen, costVal, cardFontFace, cx, cy, coinColor)
	}
}

func splitLines(s string) []string {
	return strings.Split(s, "\n")
}

func (h *HUD) drawRoadTooltip(screen *ebiten.Image) {
	sc := h.contentScale
	panelW := int(infoPanelWidth * sc)
	padding := int(8 * sc)
	lineH := int(13 * sc)

	rightEdge := int(float64(h.screenWidth) - bottomPanelMargin*sc)
	leftEdge := rightEdge - panelW
	bottomEdge := int(float64(h.screenHeight) - bottomPanelMargin*sc)

	descLines := splitLines(h.roadTooltipDesc)
	titleH := int(17 * sc)
	contentH := titleH + padding + len(descLines)*lineH + padding + int(4*sc)
	cardH := contentH + padding*2
	topEdge := bottomEdge - cardH

	// Emoji for road type
	roadEmoji := "🛣"
	switch h.roadTooltipCell {
	case grid.CellPinkRoad:
		roadEmoji = "💕"
	case grid.CellClubRoad:
		roadEmoji = "🎵"
	case grid.CellRageRoad:
		roadEmoji = "🔥"
	case grid.CellSadRoad:
		roadEmoji = "🌧"
	}

	vector.DrawFilledRect(screen, float32(leftEdge), float32(topEdge), float32(panelW), float32(cardH),
		color.RGBA{15, 10, 22, 240}, false)

	vector.StrokeRect(screen, float32(leftEdge), float32(topEdge), float32(panelW), float32(cardH),
		float32(1.5*sc), color.RGBA{120, 160, 255, 150}, false)

	curY := topEdge + padding

	if cardEmojiFont != nil {
		eb := text.BoundString(cardEmojiFont, roadEmoji)
		text.Draw(screen, roadEmoji, cardEmojiFont, leftEdge+padding, curY+eb.Dy(), textPrimary)
	}
	if cardFontFace != nil {
		nameX := leftEdge + padding
		if cardEmojiFont != nil {
			nameX += int(22 * sc)
		}
		text.Draw(screen, h.roadTooltipName, cardFontFace, nameX, curY+int(11*sc), textPrimary)
	}
	curY += titleH

	if cardFontFace != nil {
		for _, line := range descLines {
			text.Draw(screen, line, cardFontFace, leftEdge+padding, curY+int(10*sc), textSecondary)
			curY += lineH
		}
	}
}

func (h *HUD) drawEnemyTooltip(screen *ebiten.Image) {
	sc := h.contentScale
	stats := entities.EnemyStatsMap[h.enemyTooltipType]

	panelW := int(infoPanelWidth * sc)
	padding := int(8 * sc)
	lineH := int(13 * sc)

	rightEdge := int(float64(h.screenWidth) - bottomPanelMargin*sc)
	leftEdge := rightEdge - panelW
	bottomEdge := int(float64(h.screenHeight) - bottomPanelMargin*sc)

	descLines := splitLines(stats.Description)
	titleH := int(17 * sc)
	contentH := titleH + padding + len(descLines)*lineH + padding + int(13*sc)
	cardH := contentH + padding*2
	topEdge := bottomEdge - cardH

	genderEmoji := "♂"
	if h.enemies != nil && len(h.enemies) > 0 {
		for _, e := range h.enemies {
			if e.IsActive() && e.EnemyType() == h.enemyTooltipType {
				if e.Gender() == entities.Female {
					genderEmoji = "♀"
				}
				break
			}
		}
	}
	enemyEmoji := stats.Emoji
	if enemyEmoji == "" {
		enemyEmoji = genderEmoji
	}

	vector.DrawFilledRect(screen, float32(leftEdge), float32(topEdge), float32(panelW), float32(cardH),
		color.RGBA{15, 10, 22, 240}, false)

	vector.StrokeRect(screen, float32(leftEdge), float32(topEdge), float32(panelW), float32(cardH),
		float32(1.5*sc), color.RGBA{255, 180, 100, 150}, false)

	curY := topEdge + padding

	if cardEmojiFont != nil {
		eb := text.BoundString(cardEmojiFont, enemyEmoji)
		text.Draw(screen, enemyEmoji, cardEmojiFont, leftEdge+padding, curY+eb.Dy(), textPrimary)
	}
	if cardFontFace != nil {
		nameX := leftEdge + padding
		if cardEmojiFont != nil {
			nameX += int(22 * sc)
		}
		text.Draw(screen, stats.Name, cardFontFace, nameX, curY+int(11*sc), textPrimary)
	}
	curY += titleH

	if cardFontFace != nil {
		for _, line := range descLines {
			text.Draw(screen, line, cardFontFace, leftEdge+padding, curY+int(10*sc), textSecondary)
			curY += lineH
		}
	}
	curY += padding

	// Gender indicator
	if cardEmojiFont != nil {
		genClr := color.RGBA{100, 180, 255, 255}
		if genderEmoji == "♀" {
			genClr = color.RGBA{255, 150, 200, 255}
		}
		gb := text.BoundString(cardEmojiFont, genderEmoji)
		text.Draw(screen, genderEmoji, cardEmojiFont, leftEdge+padding, curY+gb.Dy(), genClr)
	}
}

func (h *HUD) drawTowerInfoPanel(screen *ebiten.Image) {
	sc := h.contentScale
	panelW := int(250 * sc)
	panelX := int(float64(h.screenWidth) - float64(panelW))
	panelH := h.screenHeight

	// Dark semi-transparent background
	vector.DrawFilledRect(screen,
		float32(panelX), 0,
		float32(panelW), float32(panelH),
		color.RGBA{R: 15, G: 10, B: 22, A: 240}, false,
	)

	// Left border accent
	vector.StrokeLine(screen,
		float32(panelX), 0,
		float32(panelX), float32(panelH),
		float32(2*sc),
		color.RGBA{R: 255, G: 77, B: 121, A: 200}, false,
	)

	stats := entities.TowerStatTable[h.TowerInfoTarget]

	// Close button
	closeX := panelX + panelW - int(30*sc)
	closeY := int(15 * sc)
	closeSize := int(14 * sc)
	h.TowerInfoClose = image.Rect(closeX-closeSize, closeY-closeSize, closeX+closeSize, closeY+closeSize)

	// X mark
	vector.StrokeLine(screen, float32(closeX-closeSize/2), float32(closeY-closeSize/2),
		float32(closeX+closeSize/2), float32(closeY+closeSize/2),
		float32(2*sc), textSecondary, false)
	vector.StrokeLine(screen, float32(closeX+closeSize/2), float32(closeY-closeSize/2),
		float32(closeX-closeSize/2), float32(closeY+closeSize/2),
		float32(2*sc), textSecondary, false)

	centerX := panelX + panelW/2

	// Emoji
	if emojiFont != nil && stats.Emoji != "" {
		bounds := text.BoundString(emojiFont, stats.Emoji)
		emojiY := int(55 * sc)
		text.Draw(screen, stats.Emoji, emojiFont, centerX-bounds.Dx()/2, emojiY, textPrimary)
	}

	// Name
	if fontFace != nil {
		name := stats.Name
		nameBounds := text.BoundString(fontFace, name)
		nameY := int(90 * sc)
		text.Draw(screen, name, fontFace, centerX-nameBounds.Dx()/2, nameY, textPrimary)
	}

	// Tagline
	if fontFace != nil {
		tagline := towerTagline(h.TowerInfoTarget)
		if tagline != "" {
			tagBounds := text.BoundString(fontFace, tagline)
			tagY := int(112 * sc)
			text.Draw(screen, tagline, fontFace, centerX-tagBounds.Dx()/2, tagY, textSecondary)
		}
	}

	// Stat rows
	statStartY := int(145 * sc)
	statGap := int(22 * sc)
	statsData := []struct {
		label string
		value string
	}{
		{"Damage", ftoa(stats.Damage)},
		{"Range", itoa(int(stats.RangeRadius))},
		{"Cooldown", itoa(stats.Cooldown) + "f"},
	}

	for i, s := range statsData {
		sy := statStartY + i*statGap
		if fontFace != nil {
			labelBounds := text.BoundString(fontFace, s.label)
			text.Draw(screen, s.label, fontFace, panelX+int(20*sc), sy, textSecondary)
			text.Draw(screen, s.value, fontFace, panelX+panelW-int(20*sc)-text.BoundString(fontFace, s.value).Dx(), sy, textPrimary)
			_ = labelBounds
		}
	}

	// Thin separator
	sepY := float32(statStartY + 3*statGap + int(8*sc))
	vector.StrokeLine(screen, float32(panelX+int(20*sc)), sepY,
		float32(panelX+panelW-int(20*sc)), sepY,
		1,
		color.RGBA{R: 100, G: 80, B: 120, A: 100}, false,
	)

	// Upgrade level hearts
	heartY := int(sepY) + int(22*sc)
	heartSpacing := int(32 * sc)
	heartStartX := centerX - heartSpacing

	for i := 0; i < 3; i++ {
		hx := heartStartX + i*heartSpacing
		heartStr := "💔"
		heartAlpha := uint8(80)
		if i == 0 {
			heartAlpha = 255
		}
		if emojiFont != nil {
			b := text.BoundString(emojiFont, heartStr)
			clr := color.RGBA{R: 255, G: 60, B: 80, A: heartAlpha}
			text.Draw(screen, heartStr, emojiFont, hx-b.Dx()/2, heartY, clr)
		}

		// Upgrade cost text under each heart
		if fontFace != nil && i > 0 {
			cost := UpgradeCost(h.TowerInfoTarget, i)
			costText := "$" + itoa(cost)
			cb := text.BoundString(fontFace, costText)
			cy := heartY + int(18*sc)
			text.Draw(screen, costText, fontFace, hx-cb.Dx()/2, cy, textSecondary)
		}
	}

	// Upgrade button
	btnW := int(140 * sc)
	btnH := int(30 * sc)
	btnX := centerX - btnW/2
	btnY := heartY + int(50*sc)

	cx, cy := ebiten.CursorPosition()
	btnHovered := cx >= btnX && cx <= btnX+btnW && cy >= btnY && cy <= btnY+btnH

	btnBg := color.RGBA{R: 40, G: 35, B: 55, A: 200}
	btnBorderClr := color.RGBA{R: 255, G: 77, B: 121, A: 180}
	if btnHovered {
		btnBg = color.RGBA{R: 60, G: 50, B: 75, A: 220}
		btnBorderClr = color.RGBA{R: 255, G: 110, B: 160, A: 255}
	}

	vector.DrawFilledRect(screen, float32(btnX), float32(btnY), float32(btnW), float32(btnH), btnBg, false)
	vector.StrokeRect(screen, float32(btnX), float32(btnY), float32(btnW), float32(btnH), float32(2*sc), btnBorderClr, false)

	if fontFace != nil {
		btnText := "UPGRADE 💰"
		btnBounds := text.BoundString(fontFace, btnText)
		tx := btnX + (btnW-btnBounds.Dx())/2
		ty := btnY + (btnH-btnBounds.Dy())/2 - btnBounds.Min.Y
		text.Draw(screen, btnText, fontFace, tx, ty, textPrimary)
	}
}

func towerTagline(tt entities.TowerType) string {
	switch tt {
	case entities.TypeCouch:
		return "Pizza & Netflix included"
	case entities.TypePet:
		return "Unconditional floof love"
	case entities.TypePhone:
		return "Drone strike your ex"
	case entities.TypeStereotype:
		return "Wrong ideas, right damage"
	case entities.TypeJealousJolt:
		return "Chain lightning of rumors"
	case entities.TypeEvilTongue:
		return "Whispering bad advice"
	case entities.TypeSelfDoubt:
		return "Overthinking kills romance"
	case entities.TypeLoveBomb:
		return "Too much, too fast"
	case entities.TypePrematureBomb:
		return "\"Let's get married!\""
	}
	return ""
}

func (h *HUD) drawStatCompact(screen *ebiten.Image, emojiStr string, value int, x, y int, accentColor color.Color) {
	if emojiFont != nil {
		text.Draw(screen, emojiStr, emojiFont, x, y, accentColor)
	}
	if fontFace != nil {
		gap := int(24 * h.contentScale)
		text.Draw(screen, itoa(value), fontFace, x+gap, y, textPrimary)
	}
}

func (h *HUD) drawEmojiText(screen *ebiten.Image, textStr string, x, y int, accentColor color.Color) {
	if fontFace == nil {
		return
	}

	r, size := utf8.DecodeRuneInString(textStr)
	if r > 0x7F && r != utf8.RuneError && emojiFont != nil {
		emojiStr := textStr[:size]
		bodyText := textStr[size:]

		text.Draw(screen, emojiStr, emojiFont, x, y, accentColor)

		emojiWidth := text.BoundString(emojiFont, emojiStr).Dx()
		text.Draw(screen, bodyText, fontFace, x+emojiWidth, y, textPrimary)
	} else {
		text.Draw(screen, textStr, fontFace, x, y, accentColor)
	}
}

func (h *HUD) drawMenuButton(screen *ebiten.Image, y int) {
	if emojiFont == nil {
		return
	}
	clr := textPrimary
	if h.exitButtonHovered {
		clr = color.RGBA{255, 150, 180, 255}
	}
	bounds := text.BoundString(emojiFont, "❎")
	r := h.ExitButtonBounds
	cx := r.Min.X + (r.Dx()-bounds.Dx())/2
	text.Draw(screen, "❎", emojiFont, cx, y, clr)
}

func (h *HUD) drawSpeedButton(screen *ebiten.Image, x, y, btnSize int, emojiStr string, hovered, active bool) {
	if emojiFont == nil {
		return
	}

	clr := textPrimary
	if active {
		clr = color.RGBA{100, 255, 100, 255}
	}
	if hovered && !active {
		clr = color.RGBA{180, 220, 180, 255}
	}

	bounds := text.BoundString(emojiFont, emojiStr)
	cx := x + (btnSize-bounds.Dx())/2
	text.Draw(screen, emojiStr, emojiFont, cx, y, clr)
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	negative := i < 0
	if negative {
		i = -i
	}
	var digits []byte
	for i > 0 {
		digits = append(digits, byte('0'+i%10))
		i /= 10
	}
	if negative {
		digits = append(digits, '-')
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}

func ftoa(v float64) string {
	intPart := int(v)
	frac := int((v - float64(intPart)) * 10)
	if frac < 0 {
		frac = -frac
	}
	if frac == 0 {
		return itoa(intPart)
	}
	return itoa(intPart) + "." + itoa(frac)
}
