// L1.6 — остановка горутины (разные способы)
package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// 1) Выход по условию
func demoExitByCondition() {
	fmt.Println("exit by condition")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 1; ; i++ {
			fmt.Println("work:", i)
			if i >= 5 {
				fmt.Println("stop: condition met (i>=5)")
				return
			}
			time.Sleep(120 * time.Millisecond)
		}
	}()
	wg.Wait()
}

// 2) Через канал уведомления
func demoStopByDoneChannel() {
	fmt.Println("stop by done channel")
	done := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				fmt.Println("stop: got signal on done")
				return
			default:
				fmt.Println("work tick")
				time.Sleep(120 * time.Millisecond)
			}
		}
	}()
	time.Sleep(500 * time.Millisecond)
	close(done)
	wg.Wait()
}

// 3) Через context.WithCancel
func demoStopByContextCancel() {
	fmt.Println("stop by context cancel")
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func(ctx context.Context) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("stop: ctx canceled")
				return
			default:
				fmt.Println("work tick")
				time.Sleep(120 * time.Millisecond)
			}
		}
	}(ctx)
	time.Sleep(500 * time.Millisecond)
	cancel()
	wg.Wait()
}

// 4) Через context.WithTimeout
func demoStopByContextTimeout() {
	fmt.Println("stop by context timeout")
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func(ctx context.Context) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				fmt.Println("stop:", ctx.Err())
				return
			default:
				fmt.Println("work tick")
				time.Sleep(120 * time.Millisecond)
			}
		}
	}(ctx)
	wg.Wait()
}

// 5) Закрытие канала с заданиями
func demoStopByClosingJobsChannel() {
	fmt.Println("stop by closing jobs channel")
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for x := range jobs {
			fmt.Println("got job:", x)
		}
		fmt.Println("stop: jobs channel closed")
	}()

	for i := 1; i <= 4; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

// 6) Принудительное завершение текущей горутины
func demoStopByRuntimeGoexit() {
	fmt.Println("stop by runtime.Goexit")
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer func() {
			fmt.Println("defer: cleanup before exit")
			wg.Done()
		}()
		fmt.Println("some work...")
		time.Sleep(200 * time.Millisecond)
		fmt.Println("calling runtime.Goexit()")
		runtime.Goexit()
	}()
	wg.Wait()
}

func main() {
	demoExitByCondition()
	demoStopByDoneChannel()
	demoStopByContextCancel()
	demoStopByContextTimeout()
	demoStopByClosingJobsChannel()
	demoStopByRuntimeGoexit()

	fmt.Println("all demos finished")
}
