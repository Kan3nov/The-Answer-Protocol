package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"context"
	"github.com/qa3boos/tap/client"
	"time"
	"sync"
)


func heartbeat(conM *client.ConMutex, ctx context.Context){
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
    select {
        case <-ctx.Done():
            return
        case <-ticker.C:
			err := client.SendMsg(conM, "{\"type\":\"PING\"}")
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
	ctx , cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)

	go func(){
		defer wg.Done()
		heartbeat(conM, ctx)
	}()
	response, err := client.ReceiveMsg(conM)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Print(response)
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if scanner.Scan() {
			if len(scanner.Text()) > 1024 {
				fmt.Print("Error, messages can't be longer than 1024 characters")
				continue
			}
			msg := strings.TrimSpace(scanner.Text()) + "\n"
			response, err := client.SendMsg(con, msg)
			msg := strings.TrimSpace(scanner.Text())
			err := client.SendMsg(conM, fmt.Sprint("{\"type\":\"command\", \"body\":\""+msg+"\"}"))
			if msg == "DISCONNECT" {break}
			if err != nil {
				fmt.Println(err)
			}
			response, err = client.ReceiveMsg(conM)
			if err != nil {
				break
			}
			fmt.Print(response)
			if response == "OK bye\n" {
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
