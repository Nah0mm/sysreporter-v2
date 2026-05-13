package device

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func GetDevices(w http.ResponseWriter, r *http.Request, pg *pgxpool.Pool) {
	if r.Method != http.MethodGet {
		http.Error(w, "Use Get Method", http.StatusMethodNotAllowed)
		return
	}

	ipToFind := r.URL.Query().Get("ip")
	if ipToFind == "" {
		http.Error(w, "Missing IP Parameter", http.StatusBadRequest)
		return
	}
	var name, ip string
	err := pg.QueryRow(context.Background(), "select name,ip_address from inventory where ip_address = $1", ipToFind).Scan(&name, &ip)
	if err != nil {
		http.Error(w, "Device not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"name": name,
		"ip":   ip,
	})
}
