package engine

import (
	"sync"
	"time"

	"github.com/cd-Notepad/Backend/services"
)

func engine() {
	global := services.Clock{Tick: 0}
	MaxTicks := 1000
	ticker := time.NewTicker(time.Second)
	
	global.Mu.Lock()
	for global.Tick < MaxTicks {
		done := make(chan struct{})
		global.Mu.Unlock()
		
		<-ticker.C
			
			go func() {
				
				defer close(done)
				tickAdd(&global)

			}()
			
			<-done
				generate_req(&global, 2)
			

		global.Mu.Lock()
		
		}
	global.Mu.Unlock()
	
	MaxTicks = 0
	ticker.Stop()
}
