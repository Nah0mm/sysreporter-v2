package device

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func SaveDeviceHandler(w http.ResponseWriter, r *http.Request, pg *pgxpool.Pool) {
	if r.Method != http.MethodPost {
		http.Error(w, "Use POST method", http.StatusMethodNotAllowed)
		return
	}
	var device struct {
		Name string `json:"name"`
		IP   string `json:"ipaddress"`
	}
	err := json.NewDecoder(r.Body).Decode(&device)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	_, err = pg.Exec(context.Background(), "INSERT INTO inventory (name, ip_address) VALUES ($1, $2)", device.Name, device.IP)
	if err != nil {
		log.Printf("INSERT FAILED: %v", err) // This shows the real error in your terminal
		http.Error(w, fmt.Sprintf("Database Error: %v", err), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "Device added")
}
