package camera

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Camera represents a viewport into the game world with drag-scrolling support
type Camera struct {
	x, y          float64   // Position of the camera in world coordinates
	zoom          float64    // Zoom level (1.0 = no zoom)
	dragging      bool       // Is the user currently dragging?
	lastMouseX    int        // Last mouse X position for drag delta
	lastMouseY    int        // Last mouse Y position for drag delta
	worldWidth    float64    // World width in pixels
	worldHeight   float64    // World height in pixels
	screenWidth   float64    // Logical screen width for clamping
	screenHeight  float64    // Logical screen height for clamping
}

// NewCamera creates a new camera at position (0, 0)
func NewCamera(worldWidth, worldHeight, screenWidth, screenHeight float64) *Camera {
	return &Camera{
		x:            0,
		y:            0,
		zoom:         1.0,
		worldWidth:   worldWidth,
		worldHeight:  worldHeight,
		screenWidth:  screenWidth,
		screenHeight: screenHeight,
	}
}

const (
	maxZoom   = 4.0
	zoomStep  = 1.1
)

// minZoomLimit returns the smallest zoom where the viewport stays within world boundaries.
// At this zoom the viewport fills the screen with world content in at least one dimension.
func (c *Camera) minZoomLimit() float64 {
	minX := float64(c.screenWidth) / c.worldWidth
	minY := float64(c.screenHeight) / c.worldHeight
	if minX > minY {
		return minX
	}
	return minY
}

// SetMaxField sets zoom and position to show the maximum visible field area
// while keeping the viewport within world boundaries.
func (c *Camera) SetMaxField() {
	c.zoom = c.minZoomLimit()
	c.x = 0
	c.y = 0
}

// Update handles input for drag-scrolling and zoom
func (c *Camera) Update() error {
	// Mouse wheel zoom — zoom toward cursor position
	_, scrollY := ebiten.Wheel()
	if scrollY != 0 {
		mx, my := ebiten.CursorPosition()
		worldBeforeX, worldBeforeY := c.ScreenToWorld(float64(mx), float64(my))

		if scrollY > 0 {
			c.zoom *= zoomStep
		} else {
			c.zoom /= zoomStep
		}

		if c.zoom < c.minZoomLimit() {
			c.zoom = c.minZoomLimit()
		} else if c.zoom > maxZoom {
			c.zoom = maxZoom
		}

		worldAfterX, worldAfterY := c.ScreenToWorld(float64(mx), float64(my))
		c.x += worldBeforeX - worldAfterX
		c.y += worldBeforeY - worldAfterY
		c.Clamp()
	}

	// Left mouse button for drag-scrolling
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		c.dragging = true
		c.lastMouseX, c.lastMouseY = ebiten.CursorPosition()
	}

	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		c.dragging = false
	}

	if c.dragging {
		mx, my := ebiten.CursorPosition()
		dx := float64(mx - c.lastMouseX)
		dy := float64(my - c.lastMouseY)

		c.x -= dx / c.zoom
		c.y -= dy / c.zoom

		c.lastMouseX = mx
		c.lastMouseY = my

		c.Clamp()
	}

	return nil
}

// WorldToScreen converts world coordinates to screen coordinates
func (c *Camera) WorldToScreen(wx, wy float64) (sx, sy float64) {
	sx = (wx - c.x) * c.zoom
	sy = (wy - c.y) * c.zoom
	return
}

// ScreenToWorld converts screen coordinates to world coordinates
func (c *Camera) ScreenToWorld(sx, sy float64) (wx, wy float64) {
	wx = sx/c.zoom + c.x
	wy = sy/c.zoom + c.y
	return
}

// Clamp restricts the camera position to stay within world bounds
func (c *Camera) Clamp() {
	maxX := c.worldWidth - c.screenWidth/c.zoom
	maxY := c.worldHeight - c.screenHeight/c.zoom

	if c.x < 0 {
		c.x = 0
	}
	if c.y < 0 {
		c.y = 0
	}
	if maxX <= 0 {
		c.x = 0
	} else if c.x > maxX {
		c.x = maxX
	}
	if maxY <= 0 {
		c.y = 0
	} else if c.y > maxY {
		c.y = maxY
	}
}

// SetScreenSize updates the camera's viewport dimensions (e.g., on window resize)
// and clamps zoom/position so the viewport stays within world boundaries.
func (c *Camera) SetScreenSize(width, height float64) {
	c.screenWidth = width
	c.screenHeight = height
	if c.zoom < c.minZoomLimit() {
		c.zoom = c.minZoomLimit()
	}
	c.Clamp()
}

// Position returns the camera's world position
func (c *Camera) Position() (x, y float64) {
	return c.x, c.y
}

// Zoom returns the current zoom level
func (c *Camera) Zoom() float64 {
	return c.zoom
}

// CancelDrag cancels any in-progress drag (called when entering placement mode).
func (c *Camera) CancelDrag() {
	c.dragging = false
}

// SetPosition sets the camera's world position
func (c *Camera) SetPosition(x, y float64) {
	c.x = x
	c.y = y
	c.Clamp()
}

// WorldSize returns the world dimensions
func (c *Camera) WorldSize() (w, h float64) {
	return c.worldWidth, c.worldHeight
}
