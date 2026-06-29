package main

import (
	"image/color"
	"log"
	"math"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

func calcContentScale(screenWidth, screenHeight float64) float64 {
	scaleX := screenWidth / menuBaseWidth
	scaleY := screenHeight / menuBaseHeight
	return math.Min(scaleX, scaleY)
}

func calcBackgroundScale(screenWidth, screenHeight float64) float64 {
	scaleX := screenWidth / menuBaseWidth
	scaleY := screenHeight / menuBaseHeight
	return math.Max(scaleX, scaleY)
}

type HeartParticle struct {
	x, y       float64
	vx, vy     float64
	size       float64
	alpha      float64
	rotation   float64
	scale      float64
	broken     bool
	splitTimer float64
	splitVX    float64
}

const (
	menuBaseWidth  = 1280.0
	menuBaseHeight = 720.0
)

type Menu struct {
	game             *Game
	selected         int
	items            []MenuItem
	title            string
	fontFace         font.Face
	titleFont        font.Face
	emojiFont        font.Face
	animTime         float64
	hoverSmooth      float64
	time             float64
	prevScreenWidth  float64
	prevScreenHeight float64
	contentScale     float64
	backgroundScale  float64
	contentOffsetX   float64
	contentOffsetY   float64
}

type MenuItem struct {
	text   string
	action func()
	position struct {
		x, y float64
	}
	width  float64
	height float64
}

func NewMenu(game *Game) *Menu {
	contentScale := calcContentScale(game.screenWidth, game.screenHeight)
	backgroundScale := calcBackgroundScale(game.screenWidth, game.screenHeight)

	menu := &Menu{
		game:            game,
		selected:        0,
		title:           "ANTI CUPID",
		time:            0,
		contentScale:    contentScale,
		backgroundScale: backgroundScale,
	}

	fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf")
	if err != nil {
		log.Printf("Failed to load font: %v", err)
		return menu
	}

	fontFace, err := truetype.Parse(fontData)
	if err != nil {
		log.Printf("Failed to parse font: %v", err)
		return menu
	}

	baseFontSize := 20.0
	baseTitleSize := 48.0
	baseEmojiSize := 20.0

	menu.fontFace = truetype.NewFace(fontFace, &truetype.Options{Size: baseFontSize * contentScale, DPI: 72})
	menu.titleFont = truetype.NewFace(fontFace, &truetype.Options{Size: baseTitleSize * contentScale, DPI: 72})

	if emojiData, err := readAsset("fonts/NotoEmoji-Regular.ttf"); err == nil {
		if emojiOpentype, err := opentype.Parse(emojiData); err == nil {
			menu.emojiFont, err = opentype.NewFace(emojiOpentype, &opentype.FaceOptions{Size: baseEmojiSize * contentScale, DPI: 72})
			verifyEmojiGlyphs(menu.emojiFont, []rune{'▶', '⚙', '🚪', '💔', '🔒'})
		}
	}

	baseStartY := menuBaseHeight * 0.35
	baseSpacing := 80.0
	baseButtonWidth := []float64{300, 350, 280}
	baseButtonHeight := 65.0

	centerX := menuBaseWidth / 2 * contentScale
	startY := baseStartY * contentScale
	spacing := baseSpacing * contentScale

	menu.items = []MenuItem{
		{
			text: "▶ PLAY",
			action: func() {
				if len(game.levelStars) == 0 {
					game.startLevel(game.allLevels[0])
				} else {
					game.resetLevelSelect()
					game.state = StateLevelSelect
				}
			},
			position: struct{ x, y float64 }{x: centerX, y: startY},
			width:    baseButtonWidth[0] * contentScale,
			height:   baseButtonHeight * contentScale,
		},
		{
			text: "⚙ SETTINGS",
			action: func() {
				game.state = StateSettings
			},
			position: struct{ x, y float64 }{x: centerX, y: startY + spacing},
			width:    baseButtonWidth[1] * contentScale,
			height:   baseButtonHeight * contentScale,
		},
		{
			text: "🚪 EXIT",
			action: func() {
				game.exitRequested = true
			},
			position: struct{ x, y float64 }{x: centerX, y: startY + spacing*2},
			width:    baseButtonWidth[2] * contentScale,
			height:   baseButtonHeight * contentScale,
		},
	}

	menu.reposition()
	return menu
}

type SettingsMenuItem struct {
	text  string
	value string
	position struct {
		x, y float64
	}
	width  float64
	height float64
}

type SettingsMenu struct {
	game             *Game
	selected         int
	fullscreen       bool
	items            []SettingsMenuItem
	time             float64
	fontFace         font.Face
	titleFont        font.Face
	emojiFont        font.Face
	titleEmojiFont   font.Face
	prevScreenWidth  float64
	prevScreenHeight float64
	contentScale     float64
	backgroundScale  float64
	contentOffsetX   float64
	contentOffsetY   float64
}

func NewSettingsMenu(game *Game) *SettingsMenu {
	contentScale := calcContentScale(game.screenWidth, game.screenHeight)
	backgroundScale := calcBackgroundScale(game.screenWidth, game.screenHeight)

	settings := &SettingsMenu{
		game:            game,
		selected:        0,
		fullscreen:      ebiten.IsFullscreen(),
		time:            0,
		contentScale:    contentScale,
		backgroundScale: backgroundScale,
	}

	baseFontSize := 20.0
	baseTitleSize := 42.0
	baseEmojiSize := 20.0

	fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf")
	if err == nil {
		fontFace, err := truetype.Parse(fontData)
		if err == nil {
			settings.fontFace = truetype.NewFace(fontFace, &truetype.Options{Size: baseFontSize * contentScale, DPI: 72})
			settings.titleFont = truetype.NewFace(fontFace, &truetype.Options{Size: baseTitleSize * contentScale, DPI: 72})
		}
	}

	if emojiData, err := readAsset("fonts/NotoEmoji-Regular.ttf"); err == nil {
		if emojiOpentype, err := opentype.Parse(emojiData); err == nil {
			settings.emojiFont, err = opentype.NewFace(emojiOpentype, &opentype.FaceOptions{Size: baseEmojiSize * contentScale, DPI: 72})
			settings.titleEmojiFont, _ = opentype.NewFace(emojiOpentype, &opentype.FaceOptions{Size: baseTitleSize * contentScale, DPI: 72})
			verifyEmojiGlyphs(settings.emojiFont, []rune{'🖥', '◀', '✅', '❌'})
			verifyEmojiGlyphs(settings.titleEmojiFont, []rune{'⚙'})
		}
	}

	baseStartY := menuBaseHeight * 0.4
	baseSpacing := 80.0
	baseButtonWidth := []float64{350, 280}
	baseButtonHeight := []float64{60, 55}

	centerX := menuBaseWidth / 2 * contentScale
	startY := baseStartY * contentScale
	spacing := baseSpacing * contentScale

	settings.items = []SettingsMenuItem{
		{
			text:     "🖥 Fullscreen",
			position: struct{ x, y float64 }{x: centerX, y: startY},
			width:    baseButtonWidth[0] * contentScale,
			height:   baseButtonHeight[0] * contentScale,
		},
		{
			text:     "◀ Back to Menu",
			position: struct{ x, y float64 }{x: centerX, y: startY + spacing},
			width:    baseButtonWidth[1] * contentScale,
			height:   baseButtonHeight[1] * contentScale,
		},
	}

	settings.reposition()
	return settings
}

func (m *Menu) reposition() {
	newContentScale := calcContentScale(m.game.screenWidth, m.game.screenHeight)
	newBackgroundScale := calcBackgroundScale(m.game.screenWidth, m.game.screenHeight)

	containerWidth := menuBaseWidth * newContentScale
	containerHeight := menuBaseHeight * newContentScale
	m.contentOffsetX = (m.game.screenWidth - containerWidth) / 2
	m.contentOffsetY = (m.game.screenHeight - containerHeight) / 2

	if newContentScale != m.contentScale {
		m.contentScale = newContentScale
		if m.fontFace != nil {
			if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
				if fontFace, err := truetype.Parse(fontData); err == nil {
					m.fontFace = truetype.NewFace(fontFace, &truetype.Options{Size: 20 * m.contentScale, DPI: 72})
					m.titleFont = truetype.NewFace(fontFace, &truetype.Options{Size: 48 * m.contentScale, DPI: 72})
				}
			}
		}
		if m.emojiFont != nil {
			if emojiData, err := readAsset("fonts/NotoEmoji-Regular.ttf"); err == nil {
				if emojiOpentype, err := opentype.Parse(emojiData); err == nil {
					m.emojiFont, _ = opentype.NewFace(emojiOpentype, &opentype.FaceOptions{Size: 20 * m.contentScale, DPI: 72})
				}
			}
		}
	}

	m.backgroundScale = newBackgroundScale

	baseStartY := menuBaseHeight * 0.35
	baseSpacing := 80.0
	baseButtonWidth := []float64{300, 350, 280}
	baseButtonHeight := 65.0

	cx := m.contentOffsetX + menuBaseWidth/2*m.contentScale
	startY := m.contentOffsetY + baseStartY*m.contentScale
	spacing := baseSpacing * m.contentScale

	for i := range m.items {
		m.items[i].position.x = cx
		m.items[i].position.y = startY + float64(i)*spacing
		m.items[i].width = baseButtonWidth[i] * m.contentScale
		m.items[i].height = baseButtonHeight * m.contentScale
	}
}

func (s *SettingsMenu) reposition() {
	newContentScale := calcContentScale(s.game.screenWidth, s.game.screenHeight)
	newBackgroundScale := calcBackgroundScale(s.game.screenWidth, s.game.screenHeight)

	containerWidth := menuBaseWidth * newContentScale
	containerHeight := menuBaseHeight * newContentScale
	s.contentOffsetX = (s.game.screenWidth - containerWidth) / 2
	s.contentOffsetY = (s.game.screenHeight - containerHeight) / 2

	if newContentScale != s.contentScale {
		s.contentScale = newContentScale
		if s.fontFace != nil {
			if fontData, err := readAsset("fonts/NotoSansJP-Regular.ttf"); err == nil {
				if fontFace, err := truetype.Parse(fontData); err == nil {
					s.fontFace = truetype.NewFace(fontFace, &truetype.Options{Size: 20 * s.contentScale, DPI: 72})
					s.titleFont = truetype.NewFace(fontFace, &truetype.Options{Size: 42 * s.contentScale, DPI: 72})
				}
			}
		}
		if s.emojiFont != nil {
			if emojiData, err := readAsset("fonts/NotoEmoji-Regular.ttf"); err == nil {
				if emojiOpentype, err := opentype.Parse(emojiData); err == nil {
					s.emojiFont, _ = opentype.NewFace(emojiOpentype, &opentype.FaceOptions{Size: 20 * s.contentScale, DPI: 72})
					s.titleEmojiFont, _ = opentype.NewFace(emojiOpentype, &opentype.FaceOptions{Size: 42 * s.contentScale, DPI: 72})
				}
			}
		}
	}

	s.backgroundScale = newBackgroundScale

	baseStartY := menuBaseHeight * 0.4
	baseSpacing := 80.0
	baseButtonWidth := []float64{350, 280}
	baseButtonHeight := []float64{60, 55}

	cx := s.contentOffsetX + menuBaseWidth/2*s.contentScale
	startY := s.contentOffsetY + baseStartY*s.contentScale
	spacing := baseSpacing * s.contentScale

	for i := range s.items {
		s.items[i].position.x = cx
		s.items[i].position.y = startY + float64(i)*spacing
		s.items[i].width = baseButtonWidth[i] * s.contentScale
		s.items[i].height = baseButtonHeight[i] * s.contentScale
	}
}

func (s *SettingsMenu) Update() error {
	s.reposition()
	s.time += 1.0 / 60.0

	if ebiten.IsKeyPressed(ebiten.KeyEscape) {
		s.game.state = StateMenu
		return nil
	}

	if s.selected == 0 && (ebiten.IsKeyPressed(ebiten.KeyEnter) || ebiten.IsKeyPressed(ebiten.KeySpace)) {
		s.fullscreen = !s.fullscreen
		ebiten.SetFullscreen(s.fullscreen)
		return nil
	}

	if s.selected == 1 && (ebiten.IsKeyPressed(ebiten.KeyEnter) || ebiten.IsKeyPressed(ebiten.KeySpace)) {
		s.game.state = StateMenu
		return nil
	}

	mx, my := ebiten.CursorPosition()
	hoveredItem := -1

	for i, item := range s.items {
		x := float32(item.position.x - item.width/2)
		y := float32(item.position.y - item.height/2)
		w := float32(item.width)
		h := float32(item.height)
		if mx >= int(x) && mx <= int(x+w) && my >= int(y) && my <= int(y+h) {
			hoveredItem = i
		}
	}

	if hoveredItem >= 0 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		s.selected = hoveredItem
		if hoveredItem == 0 {
			s.fullscreen = !s.fullscreen
			ebiten.SetFullscreen(s.fullscreen)
		} else {
			s.game.state = StateMenu
		}
		return nil
	}

	if hoveredItem >= 0 {
		s.selected = hoveredItem
	}

	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		s.selected = 1 - s.selected
	}
	if ebiten.IsKeyPressed(ebiten.KeyDown) {
		s.selected = 1 - s.selected
	}

	return nil
}

func (s *SettingsMenu) Draw(screen *ebiten.Image) {
	s.reposition()
	s.game.drawMenuGradient(screen)
	s.game.drawMenuHearts(screen)
	s.drawTitle(screen)
	s.drawMenuItems(screen)
}

func (s *SettingsMenu) drawTitle(screen *ebiten.Image) {
	baseCenterX := menuBaseWidth / 2
	baseTitleY := menuBaseHeight * 0.2

	centerX := int(s.contentOffsetX + baseCenterX*s.contentScale)
	titleY := int(s.contentOffsetY + baseTitleY*s.contentScale)

	if s.titleFont != nil {
		textPart := " SETTINGS "
		textBounds := text.BoundString(s.titleFont, textPart)
		emojiW := text.BoundString(s.titleEmojiFont, "⚙").Dx()
		totalW := textBounds.Dx() + emojiW*2
		textX := centerX - totalW/2
		emojiLeft := textX
		textLeft := textX + emojiW
		emojiRight := textX + emojiW + textBounds.Dx()

		baseGlowOffsetMin := 2
		baseGlowOffsetMax := 4
		baseShadowOffset := 1

		glowColor := color.RGBA{R: 255, G: 100, B: 150, A: 60}
		for offset := baseGlowOffsetMin; offset <= baseGlowOffsetMax; offset++ {
			scaledOffset := int(float64(offset) * s.contentScale)
			text.Draw(screen, "⚙", s.titleEmojiFont, emojiLeft-scaledOffset, titleY+scaledOffset, glowColor)
			text.Draw(screen, "⚙", s.titleEmojiFont, emojiLeft+scaledOffset, titleY+scaledOffset, glowColor)
			text.Draw(screen, textPart, s.titleFont, textLeft-scaledOffset, titleY+scaledOffset, glowColor)
			text.Draw(screen, textPart, s.titleFont, textLeft+scaledOffset, titleY+scaledOffset, glowColor)
			text.Draw(screen, "⚙", s.titleEmojiFont, emojiRight-scaledOffset, titleY+scaledOffset, glowColor)
			text.Draw(screen, "⚙", s.titleEmojiFont, emojiRight+scaledOffset, titleY+scaledOffset, glowColor)
		}

		shadowOffset := int(float64(baseShadowOffset) * s.contentScale)
		shadowColor := color.RGBA{R: 100, G: 50, B: 80, A: 255}
		text.Draw(screen, "⚙", s.titleEmojiFont, emojiLeft+shadowOffset, titleY+shadowOffset, shadowColor)
		text.Draw(screen, textPart, s.titleFont, textLeft+shadowOffset, titleY+shadowOffset, shadowColor)
		text.Draw(screen, "⚙", s.titleEmojiFont, emojiRight+shadowOffset, titleY+shadowOffset, shadowColor)

		mainColor := color.RGBA{R: 255, G: 255, B: 255, A: 255}
		text.Draw(screen, "⚙", s.titleEmojiFont, emojiLeft, titleY, mainColor)
		text.Draw(screen, textPart, s.titleFont, textLeft, titleY, mainColor)
		text.Draw(screen, "⚙", s.titleEmojiFont, emojiRight, titleY, mainColor)
	}

	subColor := color.RGBA{R: 255, G: 180, B: 200, A: 200}
	wobble := int(float64(math.Sin(s.time*2.5)*2) * s.contentScale)
	baseSubtitleOffset := 55
	subY := titleY + int(float64(baseSubtitleOffset)*s.contentScale) + wobble

	if s.fontFace != nil {
		textPart := " SETTINGS "
		bounds := text.BoundString(s.fontFace, textPart)
		subX := centerX - bounds.Dx()/2
		text.Draw(screen, textPart, s.fontFace, subX, subY, subColor)
	}
}

func (s *SettingsMenu) drawMenuItems(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()

	baseRadius := 10.0
	baseBorderThickness := 2.0
	baseShadowOffset := 1

	radius := float32(baseRadius * s.contentScale)
	borderThickness := float32(baseBorderThickness * s.contentScale)
	shadowOffset := int(float64(baseShadowOffset) * s.contentScale)

	for i, item := range s.items {
		btnX := float32(item.position.x - item.width/2)
		btnY := float32(item.position.y - item.height/2)
		w := float32(item.width)
		h := float32(item.height)

		isHovered := false
		if mx >= int(btnX) && mx <= int(btnX+w) && my >= int(btnY) && my <= int(btnY+h) {
			isHovered = true
		}

		isSelected := (i == s.selected)

		var bgColor, borderColor, textColor color.RGBA
		if isSelected || isHovered {
			bgColor = color.RGBA{R: 40, G: 22, B: 48, A: 180}
			borderColor = color.RGBA{R: 255, G: 110, B: 160, A: 200}
			textColor = color.RGBA{R: 255, G: 245, B: 255, A: 255}
		} else {
			bgColor = color.RGBA{R: 24, G: 16, B: 34, A: 140}
			borderColor = color.RGBA{R: 100, G: 50, B: 80, A: 140}
			textColor = color.RGBA{R: 230, G: 220, B: 240, A: 230}
		}

		s.drawRoundedRect(screen, btnX, btnY, w, h, radius, bgColor)
		s.drawRoundedRectStroke(screen, btnX, btnY, w, h, radius, borderThickness, borderColor)

		if s.fontFace != nil {
			leadingEmoji := ""
			bodyText := item.text
			leadingEmojiWidth := 0
			if len(item.text) > 0 {
				r, size := utf8.DecodeRuneInString(item.text)
				if r > 0x7F && r != utf8.RuneError {
					leadingEmoji = item.text[:size]
					bodyText = item.text[size:]
					leadingEmojiWidth = text.BoundString(s.emojiFont, leadingEmoji).Dx()
				}
			}

			trailingEmoji := ""
			trailingSpace := ""
			if i == 0 {
				trailingSpace = " "
				if s.fullscreen {
					trailingEmoji = "✅"
				} else {
					trailingEmoji = "❌"
				}
			}

			trailingEmojiWidth := 0
			if trailingEmoji != "" {
				trailingEmojiWidth = text.BoundString(s.emojiFont, trailingEmoji).Dx()
			}
			bodyBounds := text.BoundString(s.fontFace, bodyText+trailingSpace)
			totalWidth := leadingEmojiWidth + bodyBounds.Dx() + trailingEmojiWidth
			textX := int(item.position.x - float64(totalWidth)/2)
			textY := int(item.position.y + float64(bodyBounds.Dy())/2)

			shadowColor := color.RGBA{R: 0, G: 0, B: 0, A: 140}
			tx := textX
			if leadingEmoji != "" {
				text.Draw(screen, leadingEmoji, s.emojiFont, tx+shadowOffset, textY+shadowOffset, shadowColor)
				text.Draw(screen, leadingEmoji, s.emojiFont, tx, textY, textColor)
				tx += leadingEmojiWidth
			}
			text.Draw(screen, bodyText+trailingSpace, s.fontFace, tx+shadowOffset, textY+shadowOffset, shadowColor)
			text.Draw(screen, bodyText+trailingSpace, s.fontFace, tx, textY, textColor)
			tx += bodyBounds.Dx()
			if trailingEmojiWidth > 0 {
				text.Draw(screen, trailingEmoji, s.emojiFont, tx+shadowOffset, textY+shadowOffset, shadowColor)
				text.Draw(screen, trailingEmoji, s.emojiFont, tx, textY, textColor)
			}
		}
	}
}

func (s *SettingsMenu) drawRoundedRect(screen *ebiten.Image, x, y, w, h, radius float32, col color.RGBA) {
	vector.DrawFilledRect(screen, x+radius, y, w-radius*2, h, col, false)
	vector.DrawFilledRect(screen, x, y+radius, w, h-radius*2, col, false)

	cornerSize := int(radius)
	for corner := 0; corner < 4; corner++ {
		cx, cy := int(x), int(y)
		if corner == 1 || corner == 2 {
			cx = int(x + w)
		}
		if corner == 2 || corner == 3 {
			cy = int(y + h)
		}

		for dy := -cornerSize; dy <= cornerSize; dy++ {
			for dx := -cornerSize; dx <= cornerSize; dx++ {
				if dx*dx+dy*dy <= cornerSize*cornerSize {
					px, py := cx+dx, cy+dy
					inQuadrant := false
					if corner == 0 && px <= cx && py <= cy {
						inQuadrant = true
					} else if corner == 1 && px >= cx && py <= cy {
						inQuadrant = true
					} else if corner == 2 && px >= cx && py >= cy {
						inQuadrant = true
					} else if corner == 3 && px <= cx && py >= cy {
						inQuadrant = true
					}
					if inQuadrant {
						vector.DrawFilledRect(screen, float32(px), float32(py), 1, 1, col, false)
					}
				}
			}
		}
	}
}

func (s *SettingsMenu) drawRoundedRectStroke(screen *ebiten.Image, x, y, w, h, radius, thickness float32, col color.RGBA) {
	vector.StrokeLine(screen, x+radius, y, x+w-radius, y, thickness, col, false)
	vector.StrokeLine(screen, x+radius, y+h, x+w-radius, y+h, thickness, col, false)
	vector.StrokeLine(screen, x, y+radius, x, y+h-radius, thickness, col, false)
	vector.StrokeLine(screen, x+w, y+radius, x+w, y+h-radius, thickness, col, false)

	cornerSteps := 6
	for corner := 0; corner < 4; corner++ {
		cx, cy := x, y
		if corner == 1 || corner == 2 {
			cx = x + w
		}
		if corner == 2 || corner == 3 {
			cy = y + h
		}

		baseAngle := 0.0
		if corner == 1 {
			baseAngle = math.Pi / 2
		} else if corner == 2 {
			baseAngle = math.Pi
		} else if corner == 3 {
			baseAngle = math.Pi * 1.5
		}

		for i := 0; i < cornerSteps; i++ {
			angle := float64(i) / float64(cornerSteps) * math.Pi / 2
			nextAngle := float64(i+1) / float64(cornerSteps) * math.Pi / 2

			x1 := cx + float32(math.Cos(baseAngle+angle))*radius
			y1 := cy + float32(math.Sin(baseAngle+angle))*radius
			x2 := cx + float32(math.Cos(baseAngle+nextAngle))*radius
			y2 := cy + float32(math.Sin(baseAngle+nextAngle))*radius

			vector.StrokeLine(screen, x1, y1, x2, y2, thickness, col, false)
		}
	}
}

// ─── Menu methods ──────────────────────────────────────────────

func (m *Menu) Update() error {
	m.reposition()
	m.time += 1.0 / 60.0

	if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		m.selected--
		if m.selected < 0 {
			m.selected = len(m.items) - 1
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		m.selected++
		if m.selected >= len(m.items) {
			m.selected = 0
		}
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if m.selected >= 0 && m.selected < len(m.items) {
			m.items[m.selected].action()
		}
	}

	mx, my := ebiten.CursorPosition()
	hoveredItem := -1

	for i, item := range m.items {
		x := float32(item.position.x - item.width/2)
		y := float32(item.position.y - item.height/2)
		w := float32(item.width)
		h := float32(item.height)
		if mx >= int(x) && mx <= int(x+w) && my >= int(y) && my <= int(y+h) {
			hoveredItem = i
		}
	}

	if hoveredItem >= 0 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		m.selected = hoveredItem
		m.items[hoveredItem].action()
		return nil
	}

	if hoveredItem >= 0 {
		m.selected = hoveredItem
	}

	return nil
}

func (m *Menu) handleKeyInputOnce(key ebiten.Key, action func()) bool {
	if inpututil.IsKeyJustPressed(key) {
		action()
		return true
	}
	return false
}

func (m *Menu) Draw(screen *ebiten.Image) {
	m.reposition()
	m.game.drawMenuGradient(screen)
	m.game.drawMenuHearts(screen)
	m.drawTitle(screen)
	m.drawMenuItems(screen)
}

func (m *Menu) drawTitle(screen *ebiten.Image) {
	baseCenterX := menuBaseWidth / 2
	baseTitleY := menuBaseHeight * 0.2

	centerX := int(m.contentOffsetX + baseCenterX*m.contentScale)
	titleY := int(m.contentOffsetY + baseTitleY*m.contentScale)

	if m.titleFont != nil {
		titleText := m.title
		textBounds := text.BoundString(m.titleFont, titleText)
		textX := centerX - textBounds.Dx()/2

		baseGlowOffsetMin := 3
		baseGlowOffsetMax := 6
		baseShadowOffset := 2
		baseHeartSpacing := 15

		glowColor := color.RGBA{R: 255, G: 100, B: 150, A: 60}
		for offset := baseGlowOffsetMin; offset <= baseGlowOffsetMax; offset += 3 {
			scaledOffset := int(float64(offset) * m.contentScale)
			text.Draw(screen, titleText, m.titleFont, textX-scaledOffset, titleY+scaledOffset, glowColor)
			text.Draw(screen, titleText, m.titleFont, textX+scaledOffset, titleY+scaledOffset, glowColor)
		}

		shadowOffset := int(float64(baseShadowOffset) * m.contentScale)
		text.Draw(screen, titleText, m.titleFont, textX+shadowOffset, titleY+shadowOffset, color.RGBA{R: 100, G: 50, B: 80, A: 200})

		titleColor := color.RGBA{R: 255, G: 200, B: 220, A: 255}
		text.Draw(screen, titleText, m.titleFont, textX, titleY, titleColor)

		if m.emojiFont != nil {
			heartColor := color.RGBA{R: 255, G: 100, B: 150, A: 255}
			heartBounds := text.BoundString(m.emojiFont, "💔")
			heartW := heartBounds.Dx()
			heartSpacing := int(float64(baseHeartSpacing) * m.contentScale)
			text.Draw(screen, "💔", m.emojiFont, textX-heartW-heartSpacing, titleY, heartColor)
			text.Draw(screen, "💔", m.emojiFont, textX+textBounds.Dx()+heartSpacing, titleY, heartColor)
		}
	}
}

func (m *Menu) drawMenuItems(screen *ebiten.Image) {
	mx, my := ebiten.CursorPosition()

	baseRadius := 10.0
	baseBorderThickness := 2.0
	baseShadowOffset := 1

	radius := float32(baseRadius * m.contentScale)
	borderThickness := float32(baseBorderThickness * m.contentScale)
	shadowOffset := int(float64(baseShadowOffset) * m.contentScale)

	for i, item := range m.items {
		btnX := float32(item.position.x - item.width/2)
		btnY := float32(item.position.y - item.height/2)
		w := float32(item.width)
		h := float32(item.height)

		isHovered := false
		if mx >= int(btnX) && mx <= int(btnX+w) && my >= int(btnY) && my <= int(btnY+h) {
			isHovered = true
		}

		isSelected := (i == m.selected)

		var bgColor, borderColor, textColor color.RGBA
		if isSelected || isHovered {
			bgColor = color.RGBA{R: 40, G: 22, B: 48, A: 180}
			borderColor = color.RGBA{R: 255, G: 110, B: 160, A: 200}
			textColor = color.RGBA{R: 255, G: 245, B: 255, A: 255}
		} else {
			bgColor = color.RGBA{R: 24, G: 16, B: 34, A: 140}
			borderColor = color.RGBA{R: 100, G: 50, B: 80, A: 140}
			textColor = color.RGBA{R: 230, G: 220, B: 240, A: 230}
		}

		m.drawRoundedRect(screen, btnX, btnY, w, h, radius, bgColor)
		m.drawRoundedRectStroke(screen, btnX, btnY, w, h, radius, borderThickness, borderColor)

		if m.fontFace != nil {
			leadingEmoji := ""
			bodyText := item.text
			leadingEmojiWidth := 0
			if len(item.text) > 0 {
				r, size := utf8.DecodeRuneInString(item.text)
				if r > 0x7F && r != utf8.RuneError {
					leadingEmoji = item.text[:size]
					bodyText = item.text[size:]
					leadingEmojiWidth = text.BoundString(m.emojiFont, leadingEmoji).Dx()
				}
			}

			bodyBounds := text.BoundString(m.fontFace, bodyText)
			totalWidth := leadingEmojiWidth + bodyBounds.Dx()
			textX := int(item.position.x - float64(totalWidth)/2)
			textY := int(item.position.y + float64(bodyBounds.Dy())/2)

			shadowColor := color.RGBA{R: 0, G: 0, B: 0, A: 140}
			tx := textX
			if leadingEmoji != "" {
				text.Draw(screen, leadingEmoji, m.emojiFont, tx+shadowOffset, textY+shadowOffset, shadowColor)
				text.Draw(screen, leadingEmoji, m.emojiFont, tx, textY, textColor)
				tx += leadingEmojiWidth
			}
			text.Draw(screen, bodyText, m.fontFace, tx+shadowOffset, textY+shadowOffset, shadowColor)
			text.Draw(screen, bodyText, m.fontFace, tx, textY, textColor)
		}
	}
}

func (m *Menu) drawRoundedRect(screen *ebiten.Image, x, y, w, h, radius float32, col color.RGBA) {
	vector.DrawFilledRect(screen, x+radius, y, w-radius*2, h, col, false)
	vector.DrawFilledRect(screen, x, y+radius, w, h-radius*2, col, false)

	cornerSize := int(radius)
	for corner := 0; corner < 4; corner++ {
		cx, cy := int(x), int(y)
		if corner == 1 || corner == 2 {
			cx = int(x + w)
		}
		if corner == 2 || corner == 3 {
			cy = int(y + h)
		}

		for dy := -cornerSize; dy <= cornerSize; dy++ {
			for dx := -cornerSize; dx <= cornerSize; dx++ {
				if dx*dx+dy*dy <= cornerSize*cornerSize {
					px, py := cx+dx, cy+dy
					inQuadrant := false
					if corner == 0 && px <= cx && py <= cy {
						inQuadrant = true
					} else if corner == 1 && px >= cx && py <= cy {
						inQuadrant = true
					} else if corner == 2 && px >= cx && py >= cy {
						inQuadrant = true
					} else if corner == 3 && px <= cx && py >= cy {
						inQuadrant = true
					}
					if inQuadrant {
						vector.DrawFilledRect(screen, float32(px), float32(py), 1, 1, col, false)
					}
				}
			}
		}
	}
}

func (m *Menu) drawRoundedRectStroke(screen *ebiten.Image, x, y, w, h, radius, thickness float32, col color.RGBA) {
	vector.StrokeLine(screen, x+radius, y, x+w-radius, y, thickness, col, false)
	vector.StrokeLine(screen, x+radius, y+h, x+w-radius, y+h, thickness, col, false)
	vector.StrokeLine(screen, x, y+radius, x, y+h-radius, thickness, col, false)
	vector.StrokeLine(screen, x+w, y+radius, x+w, y+h-radius, thickness, col, false)

	cornerSteps := 6
	for corner := 0; corner < 4; corner++ {
		cx, cy := x, y
		if corner == 1 || corner == 2 {
			cx = x + w
		}
		if corner == 2 || corner == 3 {
			cy = y + h
		}

		baseAngle := 0.0
		if corner == 1 {
			baseAngle = math.Pi / 2
		} else if corner == 2 {
			baseAngle = math.Pi
		} else if corner == 3 {
			baseAngle = math.Pi * 1.5
		}

		for i := 0; i < cornerSteps; i++ {
			angle := float64(i) / float64(cornerSteps) * math.Pi / 2
			nextAngle := float64(i+1) / float64(cornerSteps) * math.Pi / 2

			x1 := cx + float32(math.Cos(baseAngle+angle))*radius
			y1 := cy + float32(math.Sin(baseAngle+angle))*radius
			x2 := cx + float32(math.Cos(baseAngle+nextAngle))*radius
			y2 := cy + float32(math.Sin(baseAngle+nextAngle))*radius

			vector.StrokeLine(screen, x1, y1, x2, y2, thickness, col, false)
		}
	}
}
