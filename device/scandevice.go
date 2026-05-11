package device

import (
	"context"
	"fmt"
	"os/exec"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ScanDeviceHandler(pg *pgxpool.Pool) {
	timer := time.NewTicker(300 * time.Second)
	for range timer.C {
		fmt.Println("Starting scanning...")
	}
	rows, _ := pg.Query(context.Background(), "select id, ip_address from inventory")
	for rows.Next() {
		var id int
		var ip string
		rows.Scan(&id, &ip)
		go func(devId int, devIp string) {
			timeNow := time.Now()
			cmd := exec.Command("ping", devIp)
			isUp := cmd.Run() == nil
			pg.Exec(context.Background(),
				"INSERT INTO scan_history (device_id, is_up,scanned_at) VALUES ($1, $2, $3)",
				devId, isUp, timeNow)

			fmt.Printf("Scan complete for %s: Up=%v\n", devIp, isUp)
		}(id, ip)
	}
	rows.Close()
}
