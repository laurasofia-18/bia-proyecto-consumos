package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bia-energy/consumption-service/internal/domain"
	"github.com/bia-energy/consumption-service/internal/service"
)

const dateLayout = "2006-01-02"

// ConsumptionHandler maneja las peticiones HTTP para datos de consumo energético.
type ConsumptionHandler struct {
	svc *service.ConsumptionService
}

// NewConsumptionHandler crea un nuevo ConsumptionHandler con su servicio.
func NewConsumptionHandler(svc *service.ConsumptionService) *ConsumptionHandler {
	return &ConsumptionHandler{svc: svc}
}

// RegisterRoutes registra las rutas del handler en el ServeMux.
func (h *ConsumptionHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/consumption", h.GetConsumption)
}

// GetConsumption retorna el consumo energético agregado para uno o más medidores.
func (h *ConsumptionHandler) GetConsumption(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	q := r.URL.Query()

	meterIDs, err := parseMeterIDs(q.Get("meters_ids"))
	if err != nil || len(meterIDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid or missing meters_ids"})
		return
	}

	startDate, err := time.Parse(dateLayout, q.Get("start_date"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid start_date, expected YYYY-MM-DD"})
		return
	}

	endDate, err := time.Parse(dateLayout, q.Get("end_date"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid end_date, expected YYYY-MM-DD"})
		return
	}
	endDate = endDate.Add(24*time.Hour - time.Second)

	kindPeriod := domain.KindPeriod(q.Get("kind_period"))
	if !isValidKindPeriod(kindPeriod) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kind_period must be daily, weekly, or monthly"})
		return
	}

	query := domain.ConsumptionQuery{
		MeterIDs:  meterIDs,
		StartDate: startDate,
		EndDate:   endDate,
		Period:    kindPeriod,
	}

	resp, err := h.svc.GetConsumption(r.Context(), query)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

// responderJSON codifica v como JSON y lo escribe en w con el código de estado dado.
func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// parsearMeterIDs convierte una cadena de IDs separados por coma en un slice de int64.
// Ejemplo: "1,2,3" → [1, 2, 3]
func parseMeterIDs(raw string) ([]int64, error) {
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// verifica que el tipo de periodo sea uno de los valores permitidos.
func isValidKindPeriod(k domain.KindPeriod) bool {
	return k == domain.KindPeriodDaily || k == domain.KindPeriodWeekly || k == domain.KindPeriodMonthly
}
