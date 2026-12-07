package engine

import (
	"github.com/cd-Notepad/Backend/services"
	"math/rand/v2"
)

func generate_req(c *services.Clock, a int) services.Request {
	
	c.Mu.Lock()
	if c.Tick%a == 0 {
		
		
		Created := c.Tick
		c.Mu.Unlock()
		return services.Request{
			ProcessingTime: rand.IntN(5) + 1,
			CreatedAt: Created,
			Expired : false,
			


		}

	}
	c.Mu.Unlock()
	return services.Request{}
}




