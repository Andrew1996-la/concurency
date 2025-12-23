package miner

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// описание шахтера
func miner(
	transferPoint chan<- int,
	ctx context.Context,
	wg *sync.WaitGroup,
	n int,
	power int,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			fmt.Println("шахтер", n, "начал работу")
			time.Sleep(1000 * time.Millisecond)
			transferPoint <- power
			fmt.Println("шахтер", n, "положил в шахту", power, "угля")
		}
	}
}

func MinerPool(countMiners int, ctx context.Context) <-chan int {
	wg := &sync.WaitGroup{}
	coalTransferPoin := make(chan int)

	for i := 1; i <= countMiners; i++ {
		wg.Add(1)
		go miner(coalTransferPoin, ctx, wg, i, i*10)
	}

	go func() {
		wg.Wait()
		close(coalTransferPoin)
	}()

	return coalTransferPoin
}
