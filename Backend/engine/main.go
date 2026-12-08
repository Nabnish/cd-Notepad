package engine

import (
	"sync"
	"time"

	"github.com/cd-Notepad/Backend/services"
)

func engine() {
	var idk []services.Server
	for i:=0 ; i<2; i++{
		idk = append(idk, *generate_server(150))
	}
	LB := generate_LoadBalancer(idk,0)
	
	global := services.Clock{Tick: 0}
	MaxTicks := 1000
	ticker := time.NewTicker(time.Second)
	var wg sync.WaitGroup
	global.Mu.Lock()
	for global.Tick < MaxTicks {
		done := make(chan struct{})
		global.Mu.Unlock()
		wg.Add(2)
		<-ticker.C
			
			go func(){
				defer wg.Done()
				defer close(done)
				tickAdd(&global)

			}()
			go func(){
				defer wg.Done()
				Route_req(LB)
			}()
			
			<-done
				req,ok := generate_req(&global, 2)
				if ok{
					LB.IncommingRequest = append(LB.IncommingRequest,req)
					LB.RequestCount++
					
				}
		
			

		global.Mu.Lock()
		
		}
	global.Mu.Unlock()
	wg.Wait()
	MaxTicks = 0
	ticker.Stop()
}
