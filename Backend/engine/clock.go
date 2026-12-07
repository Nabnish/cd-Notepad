package engine

import (
	"github.com/cd-Notepad/Backend/services"
	
)

func tickAdd(c *services.Clock) int {
	c.Mu.Lock()
	c.Tick += 1;
	c.Mu.Unlock()
	return c.Tick;
}
