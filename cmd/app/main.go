package main

import (
	"fmt"
	"strconv"
	"time"

	"ajou-library-monitor/internal/config"
	"ajou-library-monitor/internal/library"
)

type Target struct {
	FloorID   string // URL에 들어갈 ID (예: "2", "3")
	FloorName string // 출력용 이름 (예: "3층", "4층")
	EndSeat   int    // 검사할 마지막 좌석 번호
}

func main() {
	cfg := config.Load()

	libClient := library.NewClient(cfg.BaseURL, cfg.AuthToken)

	targets := []Target{
		{FloorID: "2", FloorName: "3층", EndSeat: 40}, // FloorID 2: 3층
		{FloorID: "3", FloorName: "4층", EndSeat: 48}, // FloorID 3: 4층
	}

	fmt.Println("모니터링 시작")

	for {
		for _, target := range targets {
			checkAndNotify(libClient, target)
		}
		time.Sleep(time.Second)
	}
}

func checkAndNotify(client *library.Client, target Target) {
	resp, err := client.FetchSeatStatus(target.FloorID)
	if err != nil {
		fmt.Printf("Error fetching %s: %v\n", target.FloorName, err)
		return
	}

	count := 0
	for i := 1; i <= target.EndSeat; i++ {
		seatKey := strconv.Itoa(i)

		if detail, ok := resp.Data.SeatDetails[seatKey]; ok {
			if detail.IsAvailable {
				msg := fmt.Sprintf("%s %d번 캐럴석 사용 가능!", target.FloorName, i)
				fmt.Println(msg) // 추후 알림하는 형식으로 변경 예정
				count++
			}
		}
	}

	if count == 0 {
		fmt.Printf("%s층 케럴 없음\n", target.FloorName)
	}
}
