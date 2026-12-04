package mouse

import (
	"fmt"
	"math"

	"github.com/jbdemonte/virtual-device/linux"
	"github.com/jbdemonte/virtual-device/mouse"
)

func getMouseHandlers(screens []screenT) (moveMouseFunc, clickMouseFunc, unregisterMouseFunc) {

	width := int32(1920)
	height := int32(1080)

	for _, s := range screens {
		if !s.IsPrimary {
			continue
		}

		width = int32(s.PhysicalSize.Width)
		height = int32(s.PhysicalSize.Height)
	}

	m := mouse.NewGenericMouse()

	m.Register()

	// Set the mouse in the top left corner of all the screens
	m.Move(int32(math.MinInt32), int32(math.MinInt32))
	
	var lastX int32 = math.MaxInt32
	var lastY int32 = math.MaxInt32

	return func(x, y, videoW, videoH int32) {

		fmt.Printf("LastX: %d, X:%d\n", lastX, x)

		if lastX == math.MaxInt32 || lastY == math.MaxInt32 {
			lastX = x
			lastY = y
			return
		}

		tempX := x
		tempY := y
		x -= lastX
		y -= lastY

		x = x * (width / videoW)
		y = y * (height / videoH)

		fmt.Printf("Move x:%d y:%d\n", x, y)

		m.Move(x, y)

		lastX = tempX
		lastY = tempY

	}, func (btn byte, state byte) {
		switch btn {
		case mouseLeft:
			if state == mouseUp {
				m.ButtonRelease(linux.BTN_LEFT)
			} else {			
				m.ButtonPress(linux.BTN_LEFT)
			}
		case mouseCentral:
			if state == mouseUp {
				m.ButtonRelease(linux.BTN_MIDDLE)
			} else {			
				m.ButtonPress(linux.BTN_MIDDLE)
			}
		case mouseRight:
			if state == mouseUp {
				m.ButtonRelease(linux.BTN_RIGHT)
			} else {			
				m.ButtonPress(linux.BTN_RIGHT)
			}
		}
	}, m.Unregister
}
