package engine

import (
	"github.com/cd-Notepad/Backend/services"
	"math/rand/v2"
	"slices"
)

func generate_req(c *services.Clock, a int) (services.Request, bool) {

	c.Mu.Lock()
	if c.Tick%a == 0 {

		Created := c.Tick
		c.Mu.Unlock()
		return services.Request{
			ProcessingTime: rand.IntN(5) + 1,
			CreatedAt:      Created,
			Expired:        false,
		}, true

	}
	c.Mu.Unlock()
	return services.Request{}, false
}

func generate_server(a int) *services.Server {
	return &services.Server{MaxRequests: a}
}

func generate_LoadBalancer(servers []services.Server, a int) *services.LoadBalancer {
	return &services.LoadBalancer{
		ServNodes:       servers,
		NoOfServNodes:   len(servers),
		RoundRobincount: a,
	}
}

func Route_req(l *services.LoadBalancer) {
	for len(l.IncommingRequest) > 0 {
		l.ServNodes[l.RoundRobincount].Queued = append(l.ServNodes[l.RoundRobincount].Queued, l.IncommingRequest[0])
		l.IncommingRequest = slices.Delete(l.IncommingRequest,0,1)
		
		l.RoundRobincount = (l.RoundRobincount + 1) % l.NoOfServNodes
	}
}
