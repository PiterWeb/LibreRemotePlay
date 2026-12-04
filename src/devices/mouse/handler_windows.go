package mouse

import (

	"github.com/go-vgo/robotgo"
)

func getMouseHandlers(screens []screenT) (moveMouseFunc, clickMouseFunc, unregisterMouseFunc) {
	return handleMove, handleClick, handleUnregister
}

func handleMove(x, y, videoW, videoH int32) {
	
}

func handleUnregister() error {
	return nil
}

func handleClick(btn byte, state byte) {

	stateStr := "up"

	switch state {
	case mouseDown:
		stateStr = "down"
	case mouseUp:
		stateStr = "up"
	}
	
	switch btn {
	case mouseLeft:
		robotgo.Toggle("left", stateStr)
	case mouseCentral:
		robotgo.Toggle("center", stateStr)
	case mouseRight:
		robotgo.Toggle("right", stateStr)
	}
}