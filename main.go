package main

import (
	"concurency/miner"
	"concurency/postman"
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {

	totalCoal := 0
	totalMessage := make([]string, 0)

	var mtx sync.Mutex
	wg := &sync.WaitGroup{}
	minerContext, cancelMiner := context.WithCancel(context.Background())
	postmanContext, cancelPostman := context.WithCancel(context.Background())

	go func() {
		time.Sleep(3 * time.Second)
		fmt.Println("------------- Смена шахтеров заканчивается -------------")
		cancelMiner()
	}()

	go func() {
		time.Sleep(6 * time.Second)
		fmt.Println("------------- Смена почтальонов заканчивается -------------")
		cancelPostman()
	}()

	coalTransferPoint := miner.MinerPool(100, minerContext)
	mailTransferPoint := postman.PostmanPool(100, postmanContext)

	// читаю из канала с углем и сумирую
	wg.Add(1)
	go func() {
		defer wg.Done()
		for coal := range coalTransferPoint {
			mtx.Lock()
			totalCoal += coal
			mtx.Unlock()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for message := range mailTransferPoint {
			mtx.Lock()
			totalMessage = append(totalMessage, message)
			mtx.Unlock()
		}
	}()
	wg.Wait()

	fmt.Println("Всего угля:", totalCoal)
	fmt.Println("Всего писем:", len(totalMessage))
	fmt.Println("Завод закрывается")
}
