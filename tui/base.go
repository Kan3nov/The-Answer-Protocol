package tui

import (
	"context"
	"fmt"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/qa3boos/tap/client"
)

func heartbeat(conM *client.ConMutex, ctx context.Context, p *tea.Program) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := client.SendMsg(conM, "ping", "")
			if err != nil {
				p.Send("Heartbeat failed:" + err.Error())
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
	var p *tea.Program
	go RunProgram(conM, &p)
	for {
		if p != nil {
			break
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		heartbeat(conM, ctx, p)
	}()
	response, err := client.ReceiveMsg(conM)
	if err != nil {
		p.Send(err)
	} else {
		p.Send(response)
	}
	func() {
		for {
			response, err = client.ReceiveMsg(conM)
			if err != nil {
				p.Send(err)
				break
			}
			p.Send(response)
			if response.Body == "OK bye" {
				break
			}
		}
	}()
	cancel()
	conM.Con.Close()
	wg.Wait()
}
