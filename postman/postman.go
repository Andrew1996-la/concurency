package postman

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func postman(
	trancferPoint chan<- string,
	wg *sync.WaitGroup,
	ctx context.Context,
	postmanNum int,
	mail string,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		default:
			fmt.Println("Почтальон", postmanNum, "несет газету", mail)
			time.Sleep(1000 * time.Millisecond)
			trancferPoint <- mail
			fmt.Println("Почтальон", postmanNum, "завершил работу")
		}
	}
}

func PostmanPool(countPostman int, ctx context.Context) <-chan string {
	wg := &sync.WaitGroup{}
	postTrancferPoint := make(chan string)

	for i := 1; i <= countPostman; i++ {
		wg.Add(1)
		go postman(postTrancferPoint, wg, ctx, i, postmanMagazine(i))
	}

	go func() {
		wg.Wait()
		close(postTrancferPoint)
	}()

	return postTrancferPoint
}

func postmanMagazine(i int) string {
	magazins := map[int]string{
		1: "Новости",
		2: "Игромания",
		3: "О кино",
	}

	magazin, ok := magazins[i]
	if !ok {
		return "Судоку"
	}

	return magazin
}
