package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/qa3boos/tap/client"
)

func heartbeat(conM *client.ConMutex, ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := client.SendMsg(conM, "ping", "")
			if err != nil {
				fmt.Println("Heartbeat failed:", err)
				return
			}
		}
	}
}

func InitiateCLI(port int) {
	conM, err := client.InitiateClient(port)
	if err != nil {
		fmt.Println("Error initiating client:", err)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		heartbeat(conM, ctx)
	}()
	response, err := client.ReceiveMsg(conM)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(response.Body)
	}
	scanner := bufio.NewScanner(os.Stdin)
	go func() {
		for {
			response, err = client.ReceiveMsg(conM)
			if err != nil {
				fmt.Println("Error Recieving Message\nError:", err)
				break
			}
			fmt.Println(response.Body)
			if response.Body == "OK bye" {
				break
			}
		}
	}()
	for {
		fmt.Print("> ")
		if scanner.Scan() {
			if len(scanner.Text()) > 1024 {
				fmt.Print("Error, messages can't be longer than 1024 characters")
				continue
			}
			s := strings.TrimSpace(scanner.Text())
			err := client.SendMsg(conM, "command", s)
			if err != nil {
				fmt.Println(err)
			}
			if response.Body == "OK bye" {
				break
			}
		}
		if err = scanner.Err(); err != nil {
			fmt.Println(err)
		}
	}
	cancel()
	conM.Con.Close()
	wg.Wait()
}
