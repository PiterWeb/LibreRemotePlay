package mouse

import (
	"testing"
	"time"
)

func TestMouse(t *testing.T)  {

	screens := []screenT{{
		IsCurrent: true,
		IsPrimary: true,
		PhysicalSize: screenSizeT{
			Width:  1920,
			Height: 1080,
		},
	}}

	moveFun, clickFun, unregisterMouse := getMouseHandlers(screens)

	defer unregisterMouse()
	
	time.Sleep(1 * time.Second)
	
	for i := range 10 {

		moveFun(1920/2 + int32(i) * 20, 1080/2 + int32(i) * 20, 1920, 1080)
		clickFun(0, 0)
		time.Sleep(3*time.Second)
		clickFun(0,1)
	
	}
}